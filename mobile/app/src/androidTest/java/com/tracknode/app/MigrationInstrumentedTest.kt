package com.tracknode.app

import android.content.Context
import android.database.sqlite.SQLiteDatabase
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import com.tracknode.app.data.db.AppDatabase
import com.tracknode.app.data.db.MIGRATION_1_2
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Quem atualiza o app não pode perder a fila: o banco da versão 1 (schemas/1.json) abre na 2 com tudo dentro. */
class MigrationInstrumentedTest {
    private val context = ApplicationProvider.getApplicationContext<Context>()
    private val name = "migracao-teste.db"

    @After
    fun remove() {
        context.deleteDatabase(name)
    }

    @Test
    fun filaEProdutosDaVersao1SobrevivemNaVersao2() = runBlocking {
        context.deleteDatabase(name)
        val file = context.getDatabasePath(name).also { it.parentFile!!.mkdirs() }
        SQLiteDatabase.openOrCreateDatabase(file, null).use { db ->
            listOf(
                "CREATE TABLE `products` (`id` TEXT NOT NULL, `name` TEXT NOT NULL, `sku` TEXT NOT NULL, `origin` TEXT, `lotCode` TEXT, `description` TEXT, `currentStatus` TEXT NOT NULL, `sortKey` INTEGER NOT NULL, PRIMARY KEY(`id`))",
                "CREATE INDEX `index_products_lotCode` ON `products` (`lotCode`)",
                "CREATE TABLE `events` (`id` TEXT NOT NULL, `productId` TEXT NOT NULL, `status` TEXT NOT NULL, `stage` TEXT NOT NULL, `location` TEXT, `description` TEXT, `timestamp` TEXT NOT NULL, `latitude` REAL, `longitude` REAL, `accuracyMeters` REAL, `clientEventId` TEXT NOT NULL, `recordedAt` TEXT NOT NULL, `proofHash` TEXT, `onChainTxHash` TEXT, PRIMARY KEY(`id`))",
                "CREATE INDEX `index_events_productId` ON `events` (`productId`)",
                "CREATE TABLE `outbox` (`clientEventId` TEXT NOT NULL, `productId` TEXT NOT NULL, `status` TEXT NOT NULL, `location` TEXT, `description` TEXT, `latitude` REAL, `longitude` REAL, `accuracyMeters` REAL, `recordedAt` TEXT NOT NULL, `rejection` TEXT, PRIMARY KEY(`clientEventId`))",
                "CREATE INDEX `index_outbox_productId` ON `outbox` (`productId`)",
                "CREATE TABLE `timeline_sync` (`productId` TEXT NOT NULL, PRIMARY KEY(`productId`))",
                "INSERT INTO products VALUES ('p1','Café','789',NULL,'L1',NULL,'CREATED',0)",
                "INSERT INTO outbox VALUES ('c1','p1','STORED',NULL,NULL,NULL,NULL,NULL,'2026-12-05T12:00:00Z',NULL)",
            ).forEach(db::execSQL)
            db.version = 1
        }
        val room = Room.databaseBuilder(context, AppDatabase::class.java, name).addMigrations(MIGRATION_1_2).build()
        try {
            assertEquals(listOf("c1"), room.outbox().sendable().map { it.clientEventId })
            val product = room.products().all().single()
            assertEquals("Café", product.name)
            assertNull(product.serialNumber)
        } finally {
            room.close()
        }
    }
}
