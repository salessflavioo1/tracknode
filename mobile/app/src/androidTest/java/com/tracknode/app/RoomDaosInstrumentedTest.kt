package com.tracknode.app

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import com.tracknode.app.data.db.AppDatabase
import com.tracknode.app.data.db.EventEntity
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.db.ProductEntity
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/** Room de verdade (SQLite do aparelho, em memória): confere as ordenações e transações que o app assume. */
class RoomDaosInstrumentedTest {
    private lateinit var db: AppDatabase

    @Before
    fun open() {
        db = Room.inMemoryDatabaseBuilder(ApplicationProvider.getApplicationContext<Context>(), AppDatabase::class.java).allowMainThreadQueries().build()
    }

    @After
    fun close() = db.close()

    private fun product(id: String, lot: String?, sortKey: Long, name: String = "Produto $id") =
        ProductEntity(id, name, "sku-$id", null, lot, null, "CREATED", sortKey)

    private fun event(id: String, productId: String, ts: String) =
        EventEntity(id, productId, "STORED", "RECEIPT", null, null, ts, null, null, null, "c-$id", ts, "a".repeat(64), null)

    private fun queued(id: String, product: String = "p1") =
        OutboxEntity(id, product, "STORED", null, null, null, null, null, "2026-12-05T12:00:00Z", null)

    @Test
    fun produtosVoltamNaOrdemDoServidorEFiltramPorLote() = runBlocking {
        db.products().upsert(listOf(product("b", "L2", 1), product("a", "L1", 0), product("c", "L1", 2)))

        assertEquals(listOf("a", "b", "c"), db.products().all().map { it.id })
        assertEquals(listOf("a", "c"), db.products().byLot("L1").map { it.id })
        assertEquals(emptyList<String>(), db.products().byLot("nenhum").map { it.id })
    }

    @Test
    fun regravarUmProdutoSubstituiSemDuplicar() = runBlocking {
        db.products().upsert(listOf(product("a", "L1", 0, name = "Antigo")))
        db.products().upsert(listOf(product("a", "L9", 5, name = "Novo")))

        val all = db.products().all()
        assertEquals(1, all.size)
        assertEquals("Novo", all.single().name)
        assertEquals("L9", all.single().lotCode)
    }

    @Test
    fun linhaDoTempoVemDoMaisRecenteParaOMaisAntigoComDesempatePorId() = runBlocking {
        db.events().upsert(
            listOf(
                event("e1", "p1", "2026-12-04T10:00:00Z"), event("e3", "p1", "2026-12-05T10:00:00Z"),
                event("e2", "p1", "2026-12-05T10:00:00Z"), event("x", "p2", "2026-12-06T10:00:00Z"),
            ),
        )

        assertEquals(listOf("e3", "e2", "e1"), db.events().byProduct("p1").map { it.id })
    }

    @Test
    fun trocarALinhaDoTempoTrocaSoDoProdutoEMarcaComoBaixada() = runBlocking {
        db.events().upsert(listOf(event("old", "p1", "2026-12-01T10:00:00Z"), event("other", "p2", "2026-12-01T10:00:00Z")))

        db.events().replaceForProduct("p1", listOf(event("new", "p1", "2026-12-05T10:00:00Z")))

        assertEquals(listOf("new"), db.events().byProduct("p1").map { it.id })
        assertEquals("o outro produto não é tocado", listOf("other"), db.events().byProduct("p2").map { it.id })
        assertEquals(1, db.events().syncedCount("p1"))
        assertEquals(0, db.events().syncedCount("p2"))
    }

    @Test
    fun linhaDoTempoVaziaTambemContaComoBaixada() = runBlocking {
        db.events().replaceForProduct("p1", emptyList())
        assertEquals("vazia é diferente de nunca baixada", 1, db.events().syncedCount("p1"))
        assertTrue(db.events().byProduct("p1").isEmpty())
    }

    @Test
    fun atualizarAListaDeProdutosNaoApagaOAvisoDeLinhaDoTempoBaixada() = runBlocking {
        // regressão do defeito que os testes com DAO falso só reproduziam por construção: aqui é o REPLACE real do SQLite
        db.products().upsert(listOf(product("p1", "L1", 0)))
        db.events().replaceForProduct("p1", listOf(event("e1", "p1", "2026-12-05T10:00:00Z")))

        db.products().upsert(listOf(product("p1", "L1", 0, name = "Renomeado")))

        assertEquals(1, db.events().syncedCount("p1"))
        assertEquals("Renomeado", db.products().find("p1")?.name)
    }

    @Test
    fun filaSaiNaOrdemEmQueFoiCriada() = runBlocking {
        listOf("c3", "c1", "c2").forEach { db.outbox().insert(queued(it)) }

        assertEquals(listOf("c3", "c1", "c2"), db.outbox().sendable().map { it.clientEventId })
        assertEquals(3, db.outbox().countSendable())
    }

    @Test
    fun itemRecusadoSaiDaFilaDeEnvioMasContinuaVisivel() = runBlocking {
        listOf("c1", "c2").forEach { db.outbox().insert(queued(it)) }

        db.outbox().reject("c1", "Acesso negado")

        assertEquals(listOf("c2"), db.outbox().sendable().map { it.clientEventId })
        assertEquals(1, db.outbox().countSendable())
        assertEquals(listOf("c1", "c2"), db.outbox().byProduct("p1").map { it.clientEventId })
        assertEquals("Acesso negado", db.outbox().all().first { it.clientEventId == "c1" }.rejection)
    }

    @Test
    fun removerEEsvaziarAFila() = runBlocking {
        listOf("c1", "c2", "c3").forEach { db.outbox().insert(queued(it)) }
        db.outbox().delete("c2")
        assertEquals(listOf("c1", "c3"), db.outbox().all().map { it.clientEventId })

        db.outbox().clear()
        assertFalse(db.outbox().all().isNotEmpty())
    }

    @Test
    fun filaDoProdutoEmiteACadaMudancaEApenasDaquelesProduto() = runBlocking {
        val emissions = java.util.concurrent.CopyOnWriteArrayList<List<Pair<String, String?>>>()
        val job = launch { db.outbox().observeByProduct("p1").collect { q -> emissions += q.map { it.clientEventId to it.rejection } } }
        // O Room pode reemitir o MESMO conteúdo quando outra linha da tabela muda; o que importa é a sequência de conteúdos distintos.
        fun distinct() = emissions.toList().fold(emptyList<List<Pair<String, String?>>>()) { acc, e -> if (acc.lastOrNull() == e) acc else acc + listOf(e) }
        suspend fun waitForDistinct(n: Int) = withTimeout(10_000) { while (distinct().size < n) delay(20) }

        waitForDistinct(1) // estado inicial: fila vazia
        db.outbox().insert(queued("c1", "p1")); waitForDistinct(2)
        db.outbox().insert(queued("x", "p2")) // outro produto: o que este produto vê não muda
        db.outbox().reject("c1", "Acesso negado"); waitForDistinct(3)
        db.outbox().delete("c1"); waitForDistinct(4)
        job.cancel()

        assertEquals(listOf(emptyList(), listOf("c1" to null), listOf("c1" to "Acesso negado"), emptyList()), distinct())
    }

    @Test
    fun filaPorProdutoNaoMisturaProdutos() = runBlocking {
        db.outbox().insert(queued("c1", "p1"))
        db.outbox().insert(queued("c2", "p2"))
        assertEquals(listOf("c2"), db.outbox().byProduct("p2").map { it.clientEventId })
    }
}
