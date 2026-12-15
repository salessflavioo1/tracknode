package com.tracknode.app.data.repo

import com.tracknode.app.core.nowIso
import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.CreateEventRequest
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.OutboxDao
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.domain.NewEvent
import com.tracknode.app.domain.TimelineEvent
import java.util.UUID

/** Pede ao sistema para enviar a fila assim que houver rede. */
fun interface OutboxScheduler {
    fun schedule()
}

sealed interface RegisterResult {
    data class Sent(val event: TimelineEvent) : RegisterResult

    /** Sem rede ou servidor indisponível: guardado no aparelho e agendado para envio. */
    data object Queued : RegisterResult

    data class Failed(val error: ApiError) : RegisterResult
}

class EventRepository(
    private val api: TrackNodeApi,
    private val outbox: OutboxDao,
    private val scheduler: OutboxScheduler,
    private val newId: () -> String = { UUID.randomUUID().toString() },
    private val now: () -> String = { nowIso() },
) {
    /**
     * Registra o evento. O clientEventId é gerado AQUI, uma vez, e acompanha o evento até o servidor:
     * se a resposta se perder no meio do caminho, reenviar devolve o mesmo evento em vez de duplicar.
     */
    suspend fun register(event: NewEvent): RegisterResult {
        val clientEventId = newId()
        val recordedAt = now()
        val request = CreateEventRequest(
            status = event.status,
            location = event.location.trim().ifEmpty { null },
            description = event.description.trim().ifEmpty { null },
            latitude = event.latitude,
            longitude = event.longitude,
            accuracyMeters = event.accuracyMeters,
            clientEventId = clientEventId,
            recordedAt = recordedAt,
        )
        return when (val res = api.createEvent(event.productId, request)) {
            is ApiResult.Ok -> RegisterResult.Sent(res.value)
            is ApiResult.Failure -> when {
                // Sem rede, 5xx/408/429 ou resposta ilegível: o servidor pode ter gravado. Vai para a fila com
                // ESTE clientEventId; um novo toque em "Registrar" geraria outro id e duplicaria o evento.
                res.error.isTransient() -> {
                    outbox.insert(
                        OutboxEntity(
                            clientEventId, event.productId, request.status, request.location, request.description,
                            request.latitude, request.longitude, request.accuracyMeters, recordedAt, rejection = null,
                        ),
                    )
                    scheduler.schedule()
                    RegisterResult.Queued
                }
                // Recusa do servidor (403, 404, 422...) não vai para a fila: ela falharia igual para sempre.
                else -> RegisterResult.Failed(res.error)
            }
        }
    }
}
