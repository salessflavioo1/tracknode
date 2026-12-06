package com.tracknode.app.data.api

import kotlinx.serialization.json.Json
import java.io.IOException

/** Rotas sem token (login, refresh, logout) e o tratamento de resposta comum a todas as chamadas. */
class AuthApi(private val http: HttpExecutor, private val json: Json) {

    suspend fun login(email: String, password: String): ApiResult<SessionDto> =
        call("POST", seg("auth", "login"), json.encodeToString(LoginRequest.serializer(), LoginRequest(email, password)))

    suspend fun refresh(refreshToken: String): ApiResult<SessionDto> =
        call("POST", seg("auth", "refresh"), json.encodeToString(RefreshRequest.serializer(), RefreshRequest(refreshToken)))

    suspend fun logout(refreshToken: String): ApiResult<Unit> {
        val reply = try {
            http.send("POST", seg("auth", "logout"), json = json.encodeToString(RefreshRequest.serializer(), RefreshRequest(refreshToken)))
        } catch (_: IOException) {
            return ApiResult.Failure(ApiError.Network)
        }
        return if (reply.status in 200..299) ApiResult.Ok(Unit) else ApiResult.Failure(reply.toHttpError(json))
    }

    private suspend fun call(method: String, segments: List<String>, body: String): ApiResult<SessionDto> {
        val reply = try {
            http.send(method, segments, json = body)
        } catch (_: IOException) {
            return ApiResult.Failure(ApiError.Network)
        }
        return reply.decode(json, SessionDto.serializer())
    }
}
