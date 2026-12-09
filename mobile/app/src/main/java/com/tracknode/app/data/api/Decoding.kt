package com.tracknode.app.data.api

import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json

internal fun HttpReply.toHttpError(json: Json): ApiError.Http {
    val envelope = runCatching { json.decodeFromString(ErrorEnvelope.serializer(), body).error }.getOrNull()
    return ApiError.Http(status, envelope?.code, envelope?.message ?: "Erro $status")
}

/** 2xx vira valor; qualquer outro status vira [ApiError.Http]; corpo fora do contrato vira [ApiError.InvalidResponse]. */
internal fun <T> HttpReply.decode(json: Json, serializer: DeserializationStrategy<T>): ApiResult<T> {
    if (status !in 200..299) return ApiResult.Failure(toHttpError(json))
    return try {
        ApiResult.Ok(json.decodeFromString(serializer, body))
    } catch (_: SerializationException) {
        ApiResult.Failure(ApiError.InvalidResponse)
    } catch (_: IllegalArgumentException) {
        ApiResult.Failure(ApiError.InvalidResponse)
    }
}

/** Segmentos de /api/v1/... : o prefixo vive num lugar só. */
internal fun seg(vararg parts: String): List<String> = listOf("api", "v1") + parts
