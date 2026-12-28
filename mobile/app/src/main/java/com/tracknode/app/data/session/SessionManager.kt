package com.tracknode.app.data.session

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.SessionDto
import com.tracknode.app.data.api.toDomain
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.time.Instant

enum class RefreshOutcome {
    /** Há um access token novo na sessão: pode repetir a requisição. */
    Refreshed,

    /** O servidor recusou o refresh token: a sessão foi encerrada. */
    Rejected,

    /** Rede ou erro do servidor: a sessão foi mantida, tente depois. */
    Transient,
}

/**
 * Dono do ciclo de vida da sessão. Renova o access token de forma proativa e após 401, sempre
 * uma renovação por vez: o refresh é de uso único, então duas renovações simultâneas derrubariam a sessão.
 */
class SessionManager(
    private val auth: AuthApi,
    private val store: SessionStore,
    /**
     * Quantos eventos de OUTRA conta estão na fila do aparelho e seriam apagados se este usuário entrasse.
     * Com algum, o login sem confirmação devolve [ApiError.OtherUserQueue] e não grava a sessão.
     */
    private val othersQueued: suspend (userId: String) -> Int = { 0 },
    /**
     * Roda depois do login aceito e ANTES de gravar a sessão: enquanto não há token guardado, nada
     * (nem a fila do WorkManager) consegue enviar dados do usuário anterior com a conta nova.
     */
    private val beforeSessionStart: suspend (userId: String) -> Unit = {},
    private val nowMs: () -> Long = System::currentTimeMillis,
) {
    private val lock = Mutex()
    private val _expired = MutableStateFlow(false)

    /** Verdadeiro quando a sessão caiu porque o refresh foi recusado (a tela de login avisa). */
    val expired: StateFlow<Boolean> = _expired

    /**
     * [discardOthersQueue]: a pessoa já viu o aviso de que os eventos de outra conta na fila serão apagados e
     * confirmou. Sem isso, havendo algum, o login devolve [ApiError.OtherUserQueue] e encerra no servidor a
     * sessão recém-aberta (nada fica gravado no aparelho).
     */
    suspend fun login(email: String, password: String, discardOthersQueue: Boolean = false): ApiResult<Unit> {
        return open(auth.login(email, password), discardOthersQueue)
    }

    suspend fun requestSignup(email: String): ApiResult<Unit> = auth.requestSignup(email)

    suspend fun requestPasswordReset(email: String): ApiResult<Unit> = auth.requestPasswordReset(email)

    /** A conta de cliente nasce com o código do e-mail e já entra. */
    suspend fun confirmSignup(email: String, code: String, password: String): ApiResult<Unit> = open(auth.confirmSignup(email, code, password), false)

    suspend fun confirmPasswordReset(email: String, code: String, password: String): ApiResult<Unit> = open(auth.confirmPasswordReset(email, code, password), false)

    /** Sessão nova da mesma conta (troca de senha), sob o lock da renovação para um refresh em andamento não a sobrescrever. */
    suspend fun replace(session: SessionDto): ApiResult<Unit> = lock.withLock {
        try {
            store.write(session.toStored())
            ApiResult.Ok(Unit)
        } catch (e: kotlin.coroutines.cancellation.CancellationException) {
            throw e
        } catch (_: Exception) {
            ApiResult.Failure(ApiError.Storage)
        }
    }

    private suspend fun open(res: ApiResult<SessionDto>, discardOthersQueue: Boolean): ApiResult<Unit> {
        if (res !is ApiResult.Ok) return res as ApiResult.Failure
        if (!discardOthersQueue) {
            val others = othersQueued(res.value.user.id)
            if (others > 0) {
                runCatching { auth.logout(res.value.refreshToken) }
                return ApiResult.Failure(ApiError.OtherUserQueue(others))
            }
        }
        return try {
            beforeSessionStart(res.value.user.id)
            store.write(res.value.toStored())
            _expired.value = false
            ApiResult.Ok(Unit)
        } catch (e: kotlin.coroutines.cancellation.CancellationException) {
            throw e
        } catch (_: Exception) {
            // Sem como guardar o token com segurança, melhor não entrar do que cair ou guardar em claro.
            runCatching { auth.logout(res.value.refreshToken) }
            ApiResult.Failure(ApiError.Storage)
        }
    }

    /** Access token válido por pelo menos mais [SKEW_MS], renovando antes se preciso. Nulo = sem sessão. */
    suspend fun accessToken(): String? {
        val current = store.read() ?: return null
        if (current.accessExpiresAtMs - nowMs() > SKEW_MS) return current.accessToken
        return when (refreshAfter401(current.accessToken)) {
            RefreshOutcome.Refreshed -> store.read()?.accessToken
            RefreshOutcome.Transient -> current.accessToken // ainda pode valer; o 401 decide
            RefreshOutcome.Rejected -> null
        }
    }

    /** [failedToken] é o token que levou 401: se outro chamador já o trocou, não renova de novo. */
    suspend fun refreshAfter401(failedToken: String?): RefreshOutcome = lock.withLock {
        val current = store.read() ?: return RefreshOutcome.Rejected
        if (failedToken != null && current.accessToken != failedToken && current.accessExpiresAtMs - nowMs() > SKEW_MS) {
            return RefreshOutcome.Refreshed
        }
        when (val res = auth.refresh(current.refreshToken)) {
            is ApiResult.Ok -> {
                store.write(res.value.toStored())
                RefreshOutcome.Refreshed
            }
            is ApiResult.Failure -> when (val e = res.error) {
                is ApiError.Http -> if (e.status == 401) {
                    endSession(expired = true)
                    RefreshOutcome.Rejected
                } else {
                    RefreshOutcome.Transient
                }
                else -> RefreshOutcome.Transient
            }
        }
    }

    /**
     * Sob o mesmo lock da renovação: sem ele, um refresh em andamento gravaria a sessão nova DEPOIS
     * deste logout e o usuário continuaria logado com os dados locais já apagados.
     */
    suspend fun logout() = lock.withLock {
        store.read()?.let { runCatching { auth.logout(it.refreshToken) } } // melhor esforço: sem rede, só limpa o aparelho
        endSession(expired = false)
    }

    private suspend fun endSession(expired: Boolean) {
        _expired.value = expired // antes de apagar: a tela troca assim que a sessão some, e já precisa saber o motivo
        store.clear()
    }

    private fun SessionDto.toStored() = StoredSession(
        accessToken = accessToken,
        accessExpiresAtMs = Instant.parse(accessExpiresAt).toEpochMilli(),
        refreshToken = refreshToken,
        user = user.toDomain(),
    )

    companion object {
        const val SKEW_MS = 30_000L
    }
}
