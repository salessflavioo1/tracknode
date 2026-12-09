package com.tracknode.app.data.repo

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.CreateEventRequest
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.OutboxDao

enum class OutboxOutcome {
    /** Nada sobrou para enviar (ou só itens recusados, que ficam visíveis). */
    Drained,

    /** Rede ou servidor falhou: tentar de novo mais tarde, com espera crescente. */
    RetryLater,

    /** A sessão caiu: reenviar só depois do próximo login, para não insistir à toa. */
    NeedsLogin,
}

/** Esvazia a fila do aparelho. Separado do WorkManager para ser testado sem Android. */
class OutboxProcessor(private val api: TrackNodeApi, private val outbox: OutboxDao) {

    suspend fun drain(): OutboxOutcome {
        for (item in outbox.sendable()) {
            val request = CreateEventRequest(
                status = item.status, location = item.location, description = item.description,
                latitude = item.latitude, longitude = item.longitude, accuracyMeters = item.accuracyMeters,
                clientEventId = item.clientEventId, recordedAt = item.recordedAt,
            )
            when (val res = api.createEvent(item.productId, request)) {
                is ApiResult.Ok -> outbox.delete(item.clientEventId)
                is ApiResult.Failure -> when (val e = res.error) {
                    is ApiError.SessionExpired, is ApiError.Storage -> return OutboxOutcome.NeedsLogin
                    is ApiError.Network, is ApiError.InvalidResponse -> return OutboxOutcome.RetryLater
                    is ApiError.Http ->
                        if (e.status >= 500 || e.status == 429 || e.status == 408) {
                            return OutboxOutcome.RetryLater
                        } else {
                            // 403, 404, 422...: o servidor decidiu. Fica visível como "não enviado" e a fila segue.
                            outbox.reject(item.clientEventId, e.message)
                        }
                }
            }
        }
        return OutboxOutcome.Drained
    }
}
