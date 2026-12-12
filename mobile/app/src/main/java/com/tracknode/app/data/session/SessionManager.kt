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

    suspend fun login(email: String, password: String): ApiResult<Unit> = when (val res = auth.login(email, password)) {
        is ApiResult.Ok -> try {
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
        is ApiResult.Failure -> res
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
        store.clear()
        _expired.value = expired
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
