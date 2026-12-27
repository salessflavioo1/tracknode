package com.tracknode.app.data.db

import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey

@Entity(tableName = "products", indices = [Index("lotCode")])
data class ProductEntity(
    @PrimaryKey val id: String,
    val name: String,
    val sku: String,
    val origin: String?,
    val lotCode: String?,
    val description: String?,
    val currentStatus: String,
    val sortKey: Long = 0,
    val collection: String? = null,
    val serialNumber: Int? = null,
    val editionSize: Int? = null,
    /** Lista de {name, value} em JSON; nulo = nenhuma. */
    val attributes: String? = null,
    val lastStatus: String? = null,
)

/**
 * Marca os produtos cuja linha do tempo já foi baixada. Fica numa tabela própria de propósito: a lista de
 * produtos regrava as linhas de `products` por inteiro e apagaria um marcador guardado ali.
 */
@Entity(tableName = "timeline_sync")
data class TimelineSyncEntity(@PrimaryKey val productId: String)

@Entity(tableName = "events", indices = [Index("productId")])
data class EventEntity(
    @PrimaryKey val id: String,
    val productId: String,
    val status: String,
    val stage: String,
    val location: String?,
    val description: String?,
    val timestamp: String,
    val latitude: Double?,
    val longitude: Double?,
    val accuracyMeters: Double?,
    val clientEventId: String,
    val recordedAt: String,
    val proofHash: String?,
    val onChainTxHash: String?,
)

/** Evento criado sem rede. A chave é o clientEventId: reenviar nunca duplica no servidor. */
@Entity(tableName = "outbox", indices = [Index("productId")])
data class OutboxEntity(
    @PrimaryKey val clientEventId: String,
    val productId: String,
    val status: String,
    val location: String?,
    val description: String?,
    val latitude: Double?,
    val longitude: Double?,
    val accuracyMeters: Double?,
    val recordedAt: String,
    val rejection: String?,
)
