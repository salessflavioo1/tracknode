package com.tracknode.app.data.repo

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.CreateProductRequest
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.EventDao
import com.tracknode.app.data.db.EventEntity
import com.tracknode.app.data.db.OutboxDao
import com.tracknode.app.data.db.ProductDao
import com.tracknode.app.data.db.ProductEntity
import com.tracknode.app.domain.PendingEvent
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.domain.matchesLot

data class ProductList(val items: List<Product>, val offline: Boolean)

data class ProductDetail(
    val product: Product,
    val events: List<TimelineEvent>,
    val pending: List<PendingEvent>,
    val fromCache: Boolean,
    /** Offline e a linha do tempo nunca foi baixada: a tela diz isso em vez de afirmar "sem eventos". */
    val eventsUnknown: Boolean,
)

/** Cache primeiro-na-rede: com internet mostra o servidor e grava; sem internet mostra o que está no aparelho. */
class ProductRepository(
    private val api: TrackNodeApi,
    private val products: ProductDao,
    private val events: EventDao,
    private val outbox: OutboxDao,
) {
    /** Baixa sempre a lista inteira e filtra no aparelho: aceita parte do lote e dá o mesmo resultado com e sem rede. */
    suspend fun list(lot: String?): ApiResult<ProductList> {
        val filter = lot?.trim()?.ifEmpty { null }
        fun List<Product>.ofLot() = if (filter == null) this else filter { it.matchesLot(filter) }
        return when (val res = api.listProducts()) {
            is ApiResult.Ok -> {
                products.upsert(res.value.mapIndexed { i, p -> p.toEntity(sortKey = i.toLong()) })
                ApiResult.Ok(ProductList(res.value.ofLot(), offline = false))
            }
            is ApiResult.Failure ->
                if (res.error == ApiError.Network) {
                    val cached = products.all().map { it.toDomain() }
                    // Sem nada guardado e sem rede: erro de verdade, não uma lista vazia que pareça "sem produtos".
                    if (cached.isEmpty()) res else ApiResult.Ok(ProductList(cached.ofLot(), offline = true))
                } else {
                    res
                }
        }
    }

    suspend fun detail(id: String): ApiResult<ProductDetail> {
        val pending = outbox.byProduct(id).map { it.toDomain() }
        val remote = api.getProduct(id)
        if (remote is ApiResult.Ok) {
            val timeline = api.listEvents(id)
            if (timeline is ApiResult.Ok) {
                products.upsert(listOf(remote.value.toEntity(sortKey = products.find(id)?.sortKey ?: 0)))
                events.replaceForProduct(id, timeline.value.map { it.toEntity() })
                return ApiResult.Ok(ProductDetail(remote.value, timeline.value, pending, fromCache = false, eventsUnknown = false))
            }
            return fallback(id, pending, timeline as ApiResult.Failure)
        }
        return fallback(id, pending, remote as ApiResult.Failure)
    }

    private suspend fun fallback(id: String, pending: List<PendingEvent>, failure: ApiResult.Failure): ApiResult<ProductDetail> {
        if (failure.error != ApiError.Network) return failure
        val cached = products.find(id) ?: return failure
        val timelineKnown = events.syncedCount(id) > 0
        return ApiResult.Ok(
            ProductDetail(
                product = cached.toDomain(),
                events = if (timelineKnown) events.byProduct(id).map { it.toDomain() } else emptyList(),
                pending = pending,
                fromCache = true,
                eventsUnknown = !timelineKnown,
            ),
        )
    }

    /** Só o cadastro. Ele nunca muda (entra na prova), então a cópia do aparelho basta e funciona sem rede. */
    suspend fun product(id: String): ApiResult<Product> = products.find(id)?.let { ApiResult.Ok(it.toDomain()) } ?: api.getProduct(id)

    suspend fun lookupSku(sku: String): ApiResult<Product> = api.lookupSku(sku)

    suspend fun create(name: String, sku: String, origin: String, lot: String, description: String): ApiResult<Product> =
        api.createProduct(
            CreateProductRequest(
                name = name.trim(), sku = sku.trim(),
                origin = origin.trim().ifEmpty { null }, lotCode = lot.trim().ifEmpty { null }, description = description.trim().ifEmpty { null },
            ),
        )

    /** Ao sair da conta o aparelho não guarda dados de quem saiu (a fila de eventos também vai). */
    suspend fun wipeLocalData() {
        products.clear()
        events.clear()
        events.clearSync()
        outbox.clear()
    }
}

private fun Product.toEntity(sortKey: Long) = ProductEntity(id, name, sku, origin, lotCode, description, currentStatus, sortKey)

private fun ProductEntity.toDomain() = Product(id, name, sku, origin, lotCode, description, currentStatus)

private fun TimelineEvent.toEntity() = EventEntity(
    id, productId, status, stage, location, description, timestamp, latitude, longitude, accuracyMeters, clientEventId, recordedAt, proofHash, onChainTxHash,
)

private fun EventEntity.toDomain() = TimelineEvent(
    id, productId, status, stage, location, description, timestamp, latitude, longitude, accuracyMeters, clientEventId, recordedAt, proofHash, onChainTxHash,
)

private fun com.tracknode.app.data.db.OutboxEntity.toDomain() = PendingEvent(
    clientEventId, productId, status, location, description, latitude, longitude, accuracyMeters, recordedAt, rejection,
)
