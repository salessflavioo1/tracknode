package com.tracknode.app.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ProofRefreshTest {
    private fun event(id: String, proof: String? = "a".repeat(64), tx: String? = null) = TimelineEvent(
        id, "p", "STORED", "RECEIPT", null, null, "2026-12-06T20:00:00.000000Z", null, null, null, "c-$id", "2026-12-06T20:00:00.000000Z", proof, tx,
    )

    @Test
    fun `esperas crescem, sao limitadas e terminam`() {
        val all = generateSequence(0) { it + 1 }.map { proofRefreshDelayMs(it) }.takeWhile { it != null }.map { it!! }.toList()
        assertEquals(all.sorted(), all)
        assertEquals(3_000L, all.first())
        assertTrue("cada espera >= 3 s", all.all { it >= 3_000 })
        assertTrue("total finito e curto", all.sum() in 60_000..120_000)
        assertNull(proofRefreshDelayMs(all.size))
        assertNull(proofRefreshDelayMs(1_000))
    }

    @Test
    fun `so conta prova gravada e ainda sem transacao`() {
        val events = listOf(event("1", tx = "0xabc"), event("2"), event("3", proof = null))
        assertEquals(setOf("2"), pendingProofIds(events, fromCache = false))
        assertEquals(emptySet<String>(), pendingProofIds(listOf(event("1", tx = "0xabc")), fromCache = false))
    }

    @Test
    fun `dados do cache nao geram consulta`() {
        assertEquals(emptySet<String>(), pendingProofIds(listOf(event("2")), fromCache = true))
    }

    @Test
    fun `impressao muda quando evento chega ou prova e registrada, e nao com a mesma tela`() {
        val before = listOf(event("1"), event("2"))
        assertEquals(timelineFingerprint(before), timelineFingerprint(listOf(event("1"), event("2"))))
        assertNotEquals(timelineFingerprint(before), timelineFingerprint(before + event("3")))
        assertNotEquals(timelineFingerprint(before), timelineFingerprint(listOf(event("1"), event("2", tx = "0xabc"))))
    }
}

class DetailRefreshRulesTest {
    @Test
    fun `recarga silenciosa do cache nao troca uma tela online`() {
        assertTrue(ignoreSilentRefresh(shownFromCache = false, incomingFromCache = true))
        assertTrue(!ignoreSilentRefresh(shownFromCache = false, incomingFromCache = false)) // online -> online atualiza
        assertTrue(!ignoreSilentRefresh(shownFromCache = true, incomingFromCache = true)) // já era cache
        assertTrue(!ignoreSilentRefresh(shownFromCache = true, incomingFromCache = false)) // voltou a rede: atualiza
        assertTrue(!ignoreSilentRefresh(shownFromCache = null, incomingFromCache = true)) // nada na tela ainda
    }

    @Test
    fun `veredito so vale se cobre todos os eventos da tela`() {
        assertTrue(verificationCoversTimeline(setOf("1", "2", "3"), setOf("1", "2", "3")))
        assertTrue(verificationCoversTimeline(setOf("1", "2", "3"), setOf("1", "2"))) // relatório com a mais
        assertTrue(!verificationCoversTimeline(setOf("1", "2"), setOf("1", "2", "3"))) // relatório antigo do servidor
        assertTrue(verificationCoversTimeline(emptySet(), emptySet()))
    }

    @Test
    fun `impressao da fila muda quando item entra, sai ou e recusado`() {
        fun item(id: String, rejection: String? = null) = PendingEvent(id, "p", "STORED", null, null, null, null, null, "2026-12-06T20:00:00.000000Z", rejection)
        val base = pendingQueueKey(listOf(item("a")))
        assertEquals(base, pendingQueueKey(listOf(item("a"))))
        assertNotEquals(base, pendingQueueKey(listOf(item("a"), item("b"))))
        assertNotEquals(base, pendingQueueKey(emptyList()))
        assertNotEquals(base, pendingQueueKey(listOf(item("a", "Acesso negado"))))
    }
}
