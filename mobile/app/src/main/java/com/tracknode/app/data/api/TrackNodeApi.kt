package com.tracknode.app.data.api

import com.tracknode.app.data.session.RefreshOutcome
import com.tracknode.app.data.session.SessionManager
import com.tracknode.app.domain.BlockchainStatus
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.ItemCard
import com.tracknode.app.domain.OwnedItem
import com.tracknode.app.domain.OwnerNotice
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.PublicItem
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.domain.TransferInvite
import com.tracknode.app.domain.User
import com.tracknode.app.domain.VerificationReport
import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.KSerializer
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import java.io.IOException

/** Rotas autenticadas. Renova a sessão uma vez em caso de 401 e repete a requisição. */
class TrackNodeApi(
    private val http: HttpExecutor,
    private val sessions: SessionManager,
    private val json: Json,
) {
    suspend fun me(): ApiResult<User> = get(seg("auth", "me"), serializer = UserDto.serializer()).map { it.toDomain() }

    suspend fun company(): ApiResult<Company> = get(seg("company"), serializer = CompanyDto.serializer()).map { it.toDomain() }

    suspend fun listProducts(): ApiResult<List<Product>> =
        getAllPages(seg("products"), emptyMap(), ProductDto.serializer()).map { l -> l.map { it.toDomain() } }

    suspend fun getProduct(id: String): ApiResult<Product> = get(seg("products", id), serializer = ProductDto.serializer()).map { it.toDomain() }

    suspend fun lookupSku(sku: String): ApiResult<Product> =
        get(seg("lookup", "sku", sku), serializer = ProductDto.serializer()).map { it.toDomain() }

    suspend fun createProduct(req: CreateProductRequest): ApiResult<Product> =
        send("POST", seg("products"), json.encodeToString(CreateProductRequest.serializer(), req), ProductDto.serializer()).map { it.toDomain() }

    suspend fun listEvents(productId: String): ApiResult<List<TimelineEvent>> =
        getAllPages(seg("products", productId, "events"), emptyMap(), EventDto.serializer()).map { l -> l.map { it.toDomain() } }

    suspend fun createEvent(productId: String, req: CreateEventRequest): ApiResult<TimelineEvent> =
        send("POST", seg("products", productId, "events"), json.encodeToString(CreateEventRequest.serializer(), req), EventDto.serializer()).map { it.toDomain() }

    suspend fun blockchainStatus(): ApiResult<BlockchainStatus> =
        get(seg("blockchain", "status"), serializer = BlockchainStatusDto.serializer()).map { it.toDomain() }

    suspend fun verification(productId: String): ApiResult<VerificationReport> = verified(productId, VerificationDto.serializer()).map { it.toDomain() }

    /** A mesma verificação, com o item e o histórico: para quem não tem conta ou lê o QR de outra empresa. */
    suspend fun publicItem(productId: String): ApiResult<PublicItem> = verified(productId, PublicItemDto.serializer()).map { it.toDomain() }

    /** Foto do modelo; nulo se não der para baixar: a tela segue sem ela. */
    suspend fun photo(id: String): ByteArray? = try {
        http.bytes(seg("public", "photos", id))
    } catch (_: IOException) {
        null
    }

    /** Rota pública: sem token, então 401 nunca acontece nem dispara renovação. */
    private suspend fun <T> verified(productId: String, serializer: DeserializationStrategy<T>): ApiResult<T> {
        val reply = try {
            http.send("GET", seg("public", "verifications", productId))
        } catch (_: IOException) {
            return ApiResult.Failure(ApiError.Network)
        }
        return reply.decode(json, serializer)
    }

    suspend fun listUsers(): ApiResult<List<User>> =
        get(seg("users"), serializer = ListSerializer(UserDto.serializer())).map { l -> l.map { it.toDomain() } }

    suspend fun createUser(req: CreateUserRequest): ApiResult<User> =
        send("POST", seg("users"), json.encodeToString(CreateUserRequest.serializer(), req), UserDto.serializer()).map { it.toDomain() }

    suspend fun updateUser(id: String, req: UpdateUserRequest): ApiResult<User> =
        send("PATCH", seg("users", id), json.encodeToString(UpdateUserRequest.serializer(), req), UserDto.serializer()).map { it.toDomain() }

    // ---- conta de cliente e posse (decisões contas-de-cliente e posse-dos-itens) ----

    suspend fun myItems(): ApiResult<List<OwnedItem>> =
        get(seg("my", "items"), serializer = ListSerializer(OwnedItemDto.serializer())).map { l -> l.map { it.toDomain() } }

    suspend fun myItem(id: String): ApiResult<OwnedItem> = get(seg("my", "items", id), serializer = OwnedItemDto.serializer()).map { it.toDomain() }

    suspend fun claim(productId: String, secretCode: String): ApiResult<OwnedItem> =
        send("POST", seg("my", "items"), json.encodeToString(ClaimRequest.serializer(), ClaimRequest(productId, secretCode)), OwnedItemDto.serializer()).map { it.toDomain() }

    suspend fun release(productId: String): ApiResult<Unit> = command("POST", seg("my", "items", productId, "release"))

    suspend fun setNotice(productId: String, notice: OwnerNotice): ApiResult<Unit> =
        command("PUT", seg("my", "items", productId, "notice"), json.encodeToString(NoticeRequest.serializer(), NoticeRequest(notice.name)))

    suspend fun clearNotice(productId: String): ApiResult<Unit> = command("DELETE", seg("my", "items", productId, "notice"))

    suspend fun startTransfer(productId: String): ApiResult<TransferInvite> =
        authed("POST", seg("my", "items", productId, "transfer"), emptyMap(), null, InviteDto.serializer()).map { TransferInvite(it.code, it.expiresAt) }

    suspend fun cancelTransfer(productId: String): ApiResult<Unit> = command("DELETE", seg("my", "items", productId, "transfer"))

    suspend fun previewTransfer(code: String): ApiResult<ItemCard> =
        send("POST", seg("transfers", "preview"), json.encodeToString(CodeRequest.serializer(), CodeRequest(code)), OwnedItemDto.serializer()).map { it.toCard() }

    suspend fun acceptTransfer(code: String): ApiResult<OwnedItem> =
        send("POST", seg("transfers", "accept"), json.encodeToString(CodeRequest.serializer(), CodeRequest(code)), OwnedItemDto.serializer()).map { it.toDomain() }

    /** O servidor encerra as outras sessões e devolve uma nova, que substitui a guardada. */
    suspend fun changePassword(current: String, new: String): ApiResult<Unit> {
        val body = json.encodeToString(ChangePasswordRequest.serializer(), ChangePasswordRequest(current, new))
        return when (val r = send("POST", seg("account", "password"), body, SessionDto.serializer())) {
            is ApiResult.Failure -> r
            is ApiResult.Ok -> sessions.replace(r.value)
        }
    }

    suspend fun deleteAccount(password: String): ApiResult<Unit> =
        command("POST", seg("account", "delete"), json.encodeToString(PasswordRequest.serializer(), PasswordRequest(password)))

    /** Rota que não devolve corpo. */
    private suspend fun command(method: String, segments: List<String>, body: String? = null): ApiResult<Unit> =
        when (val r = authedReply(method, segments, emptyMap(), body)) {
            is ApiResult.Failure -> r
            is ApiResult.Ok -> if (r.value.status in 200..299) ApiResult.Ok(Unit) else ApiResult.Failure(r.value.toHttpError(json))
        }

    private suspend fun <T> get(segments: List<String>, query: Map<String, String> = emptyMap(), serializer: DeserializationStrategy<T>): ApiResult<T> =
        authed("GET", segments, query, null, serializer)

    private suspend fun <T> send(method: String, segments: List<String>, body: String, serializer: DeserializationStrategy<T>): ApiResult<T> =
        authed(method, segments, emptyMap(), body, serializer)

    /**
     * Lista paginada por cursor (decisão paginacao-por-cursor): segue `X-Next-Cursor` até a última página, em páginas de [PAGE_LIMIT].
     * Para em [MAX_PAGES] para um servidor com defeito (cursor que não avança) não prender o app num laço.
     */
    private suspend fun <T> getAllPages(segments: List<String>, query: Map<String, String>, item: KSerializer<T>): ApiResult<List<T>> {
        val all = mutableListOf<T>()
        var cursor: String? = null
        repeat(MAX_PAGES) {
            val q = query + ("limit" to PAGE_LIMIT.toString()) + (cursor?.let { mapOf("cursor" to it) }.orEmpty())
            val reply = when (val r = authedReply("GET", segments, q, null)) {
                is ApiResult.Failure -> return r
                is ApiResult.Ok -> r.value
            }
            when (val page = reply.decode(json, ListSerializer(item))) {
                is ApiResult.Failure -> return page
                is ApiResult.Ok -> all += page.value
            }
            cursor = reply.nextCursor?.takeIf { reply.status in 200..299 } ?: return ApiResult.Ok(all)
        }
        return ApiResult.Ok(all)
    }

    private suspend fun <T> authed(
        method: String,
        segments: List<String>,
        query: Map<String, String>,
        body: String?,
        serializer: DeserializationStrategy<T>,
    ): ApiResult<T> = when (val r = authedReply(method, segments, query, body)) {
        is ApiResult.Failure -> r
        is ApiResult.Ok -> r.value.decode(json, serializer)
    }

    /** Envia com o token e renova uma vez em caso de 401. Devolve a resposta crua (status, corpo e cursor). */
    private suspend fun authedReply(
        method: String,
        segments: List<String>,
        query: Map<String, String>,
        body: String?,
    ): ApiResult<HttpReply> {
        val token = sessions.accessToken() ?: return ApiResult.Failure(ApiError.SessionExpired)
        var reply = try {
            http.send(method, segments, query, body, token)
        } catch (_: IOException) {
            return ApiResult.Failure(ApiError.Network)
        }
        if (reply.status == 401) {
            when (sessions.refreshAfter401(token)) {
                RefreshOutcome.Rejected -> return ApiResult.Failure(ApiError.SessionExpired)
                RefreshOutcome.Transient -> return ApiResult.Failure(ApiError.Network)
                RefreshOutcome.Refreshed -> {
                    val fresh = sessions.accessToken() ?: return ApiResult.Failure(ApiError.SessionExpired)
                    reply = try {
                        http.send(method, segments, query, body, fresh)
                    } catch (_: IOException) {
                        return ApiResult.Failure(ApiError.Network)
                    }
                    if (reply.status == 401) return ApiResult.Failure(ApiError.SessionExpired)
                }
            }
        }
        return ApiResult.Ok(reply)
    }

    private companion object {
        const val PAGE_LIMIT = 500 // o máximo que o servidor aceita
        const val MAX_PAGES = 200 // 100 mil itens
    }
}
