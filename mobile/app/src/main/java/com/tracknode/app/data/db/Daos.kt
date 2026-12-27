package com.tracknode.app.data.db

import androidx.room.Dao
import androidx.room.Database
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.RoomDatabase
import androidx.room.Transaction
import androidx.room.migration.Migration
import androidx.sqlite.db.SupportSQLiteDatabase

@Dao
interface ProductDao {
    // sortKey preserva a ordem do servidor (mais recentes primeiro) sem depender de datas no cache.
    @Query("SELECT * FROM products ORDER BY sortKey ASC")
    suspend fun all(): List<ProductEntity>

    @Query("SELECT * FROM products WHERE lotCode = :lot ORDER BY sortKey ASC")
    suspend fun byLot(lot: String): List<ProductEntity>

    @Query("SELECT * FROM products WHERE id = :id")
    suspend fun find(id: String): ProductEntity?

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsert(products: List<ProductEntity>)

    @Query("DELETE FROM products")
    suspend fun clear()
}

@Dao
interface EventDao {
    @Query("SELECT * FROM events WHERE productId = :productId ORDER BY timestamp DESC, id DESC")
    suspend fun byProduct(productId: String): List<EventEntity>

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun upsert(events: List<EventEntity>)

    @Query("DELETE FROM events WHERE productId = :productId")
    suspend fun deleteByProduct(productId: String)

    @Query("DELETE FROM events")
    suspend fun clear()

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun markSynced(marker: TimelineSyncEntity)

    @Query("SELECT COUNT(*) FROM timeline_sync WHERE productId = :productId")
    suspend fun syncedCount(productId: String): Int

    @Query("DELETE FROM timeline_sync")
    suspend fun clearSync()

    /** Troca a linha do tempo do produto de forma atômica e a marca como baixada (mesmo vazia). */
    @Transaction
    suspend fun replaceForProduct(productId: String, events: List<EventEntity>) {
        deleteByProduct(productId)
        upsert(events)
        markSynced(TimelineSyncEntity(productId))
    }
}

@Dao
interface OutboxDao {
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insert(event: OutboxEntity)

    /** Todos ou nenhum: registrar uma etapa em vários itens nunca fica pela metade no aparelho. */
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertAll(events: List<OutboxEntity>)

    @Query("SELECT * FROM outbox ORDER BY rowid ASC")
    fun observeAll(): kotlinx.coroutines.flow.Flow<List<OutboxEntity>>

    /** Em ordem de criação (rowid): a fila preserva a sequência em que o operador registrou. */
    @Query("SELECT * FROM outbox ORDER BY rowid ASC")
    suspend fun all(): List<OutboxEntity>

    @Query("SELECT * FROM outbox WHERE rejection IS NULL ORDER BY rowid ASC")
    suspend fun sendable(): List<OutboxEntity>

    @Query("SELECT * FROM outbox WHERE productId = :productId ORDER BY rowid ASC")
    suspend fun byProduct(productId: String): List<OutboxEntity>

    /** Emite a fila do produto toda vez que ela muda (entra, sai, é recusada): a tela de detalhe reage a isso. */
    @Query("SELECT * FROM outbox WHERE productId = :productId ORDER BY rowid ASC")
    fun observeByProduct(productId: String): kotlinx.coroutines.flow.Flow<List<OutboxEntity>>

    @Query("SELECT COUNT(*) FROM outbox WHERE clientEventId = :clientEventId")
    suspend fun count(clientEventId: String): Int

    @Query("SELECT COUNT(*) FROM outbox WHERE rejection IS NULL")
    suspend fun countSendable(): Int

    @Query("DELETE FROM outbox WHERE clientEventId = :clientEventId")
    suspend fun delete(clientEventId: String)

    @Query("UPDATE outbox SET rejection = :reason WHERE clientEventId = :clientEventId")
    suspend fun reject(clientEventId: String, reason: String)

    @Query("DELETE FROM outbox")
    suspend fun clear()
}

/** Itens numerados (fase 2). Só acrescenta colunas: a fila de eventos ainda não enviados atravessa a atualização do app. */
val MIGRATION_1_2 = object : Migration(1, 2) {
    override fun migrate(db: SupportSQLiteDatabase) {
        listOf("collection TEXT", "serialNumber INTEGER", "editionSize INTEGER", "attributes TEXT", "lastStatus TEXT")
            .forEach { db.execSQL("ALTER TABLE products ADD COLUMN $it") }
    }
}

@Database(entities = [ProductEntity::class, EventEntity::class, OutboxEntity::class, TimelineSyncEntity::class], version = 2, exportSchema = true)
abstract class AppDatabase : RoomDatabase() {
    abstract fun products(): ProductDao
    abstract fun events(): EventDao
    abstract fun outbox(): OutboxDao
}
