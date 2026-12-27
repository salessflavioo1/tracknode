package com.tracknode.app.data

import com.tracknode.app.data.db.EventDao
import com.tracknode.app.data.db.EventEntity
import com.tracknode.app.data.db.OutboxDao
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.db.ProductDao
import com.tracknode.app.data.db.ProductEntity
import com.tracknode.app.data.db.TimelineSyncEntity

// Reproduzem a semântica do Room (REPLACE por chave, ordenações das queries) sem precisar de aparelho.
class FakeProductDao : ProductDao {
    val rows = linkedMapOf<String, ProductEntity>()
    override suspend fun all() = rows.values.sortedBy { it.sortKey }
    override suspend fun byLot(lot: String) = all().filter { it.lotCode == lot }
    override suspend fun find(id: String) = rows[id]
    override suspend fun upsert(products: List<ProductEntity>) {
        products.forEach { rows[it.id] = it }
    }

    override suspend fun clear() = rows.clear()
}

class FakeEventDao : EventDao {
    val rows = linkedMapOf<String, EventEntity>()
    val synced = mutableSetOf<String>()
    override suspend fun byProduct(productId: String) =
        rows.values.filter { it.productId == productId }.sortedWith(compareByDescending<EventEntity> { it.timestamp }.thenByDescending { it.id })

    override suspend fun upsert(events: List<EventEntity>) {
        events.forEach { rows[it.id] = it }
    }

    override suspend fun deleteByProduct(productId: String) {
        rows.values.removeAll { it.productId == productId }
    }

    override suspend fun clear() = rows.clear()
    override suspend fun markSynced(marker: TimelineSyncEntity) {
        synced += marker.productId
    }

    override suspend fun syncedCount(productId: String) = if (productId in synced) 1 else 0
    override suspend fun clearSync() = synced.clear()
}

class FakeOutboxDao : OutboxDao {
    val rows = linkedMapOf<String, OutboxEntity>()
    private val changes = kotlinx.coroutines.flow.MutableStateFlow(emptyList<OutboxEntity>())
    override suspend fun insert(event: OutboxEntity) = insertAll(listOf(event))
    override suspend fun insertAll(events: List<OutboxEntity>) {
        events.forEach { rows[it.clientEventId] = it }
        changes.value = rows.values.toList()
    }

    override fun observeAll() = changes

    override suspend fun all() = rows.values.toList()
    override suspend fun sendable() = rows.values.filter { it.rejection == null }
    override suspend fun byProduct(productId: String) = rows.values.filter { it.productId == productId }
    override fun observeByProduct(productId: String) = kotlinx.coroutines.flow.flowOf(rows.values.filter { it.productId == productId })
    override suspend fun count(clientEventId: String) = if (clientEventId in rows) 1 else 0
    override suspend fun countSendable() = sendable().size
    override suspend fun delete(clientEventId: String) {
        rows.remove(clientEventId)
        changes.value = rows.values.toList()
    }

    override suspend fun reject(clientEventId: String, reason: String) {
        rows[clientEventId]?.let { rows[clientEventId] = it.copy(rejection = reason) }
        changes.value = rows.values.toList()
    }

    override suspend fun clear() = rows.clear()
}
