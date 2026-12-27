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
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import java.util.UUID

/** Pede ao sistema para enviar a fila assim que houver rede. */
fun interface OutboxScheduler {
    fun schedule()

    /** Sem esperar o intervalo entre tentativas: a pessoa pediu, entrou ou abriu o app. */
    fun retryNow() = schedule()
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
    private val _registrations = MutableStateFlow(0)

    /** Muda a cada registro aceito ou guardado: a lista de itens se atualiza por aqui. */
    val registrations: StateFlow<Int> = _registrations

    /**
     * Registra o evento. O clientEventId é gerado AQUI, uma vez, e acompanha o evento até o servidor:
     * se a resposta se perder no meio do caminho, reenviar devolve o mesmo evento em vez de duplicar.
     *
     * O evento entra na fila ANTES do envio e sai com a resposta: voltar da tela ou o app morrer no meio não o perde.
     * Se a fila o enviar ao mesmo tempo, o servidor reconhece o mesmo clientEventId.
     */
    suspend fun register(event: NewEvent): RegisterResult {
        val request = event.toRequest(now())
        // Este item ainda tem evento na fila: o novo entra atrás dele. Passar na frente gravaria as etapas fora de ordem.
        if (outbox.byProduct(event.productId).any { it.rejection == null }) return enqueue(listOf(event.productId to request))
        outbox.insert(event.productId.queued(request))
        val res = try {
            api.createEvent(event.productId, request).also { if (it is ApiResult.Ok) outbox.delete(request.clientEventId) }
        } catch (e: CancellationException) {
            scheduler.schedule()
            throw e
        }
        return when (res) {
            is ApiResult.Ok -> RegisterResult.Sent(res.value).also { _registrations.update { it + 1 } }
            is ApiResult.Failure -> when {
                // Sem rede, 5xx/408/429 ou resposta ilegível: o servidor pode ter gravado. Vai para a fila com
                // ESTE clientEventId; um novo toque em "Registrar" geraria outro id e duplicaria o evento.
                // Sessão que caiu também espera na fila: sai no próximo login da mesma conta.
                res.error.isTransient() || res.error == ApiError.SessionExpired -> enqueue(listOf(event.productId to request))
                // Recusa do servidor (403, 404, 422...) não vai para a fila: ela falharia igual para sempre.
                else -> RegisterResult.Failed(res.error).also { outbox.delete(request.clientEventId) }
            }
        }
    }

    /**
     * A mesma etapa em vários itens: um evento por item, todos na fila de uma vez, e o envio segue sozinho. O que o
     * servidor recusar fica marcado no próprio item, sem segurar os outros.
     */
    suspend fun registerMany(events: List<NewEvent>): RegisterResult {
        val recordedAt = now()
        return enqueue(events.map { it.productId to it.toRequest(recordedAt) })
    }

    private suspend fun enqueue(requests: List<Pair<String, CreateEventRequest>>): RegisterResult {
        outbox.insertAll(
            requests.map { (productId, r) -> productId.queued(r) },
        )
        scheduler.schedule()
        _registrations.update { it + 1 }
        return RegisterResult.Queued
    }

    private fun String.queued(r: CreateEventRequest) =
        OutboxEntity(r.clientEventId, this, r.status, r.location, r.description, r.latitude, r.longitude, r.accuracyMeters, r.recordedAt, rejection = null)

    private fun NewEvent.toRequest(recordedAt: String) = CreateEventRequest(
        status = status,
        location = location.trim().ifEmpty { null },
        description = description.trim().ifEmpty { null },
        latitude = latitude,
        longitude = longitude,
        accuracyMeters = accuracyMeters,
        clientEventId = newId(),
        recordedAt = recordedAt,
    )
}
