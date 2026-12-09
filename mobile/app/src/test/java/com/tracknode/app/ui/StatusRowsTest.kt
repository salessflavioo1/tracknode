package com.tracknode.app.ui

import com.tracknode.app.domain.BlockchainStatus
import com.tracknode.app.ui.home.StatusSummary
import com.tracknode.app.ui.home.statusSummary
import com.tracknode.app.ui.home.statusRows
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class StatusRowsTest {
    private val healthy = BlockchainStatus(true, true, true, 7_812_450, 12, 12, 0, 0)

    private fun rows(s: BlockchainStatus) = statusRows(s).associate { it.label to it }

    @Test
    fun `tudo certo nao pinta nada de atencao`() {
        val r = rows(healthy)
        assertFalse("ligada é o normal: não precisa de linha", r.containsKey("Integração"))
        assertEquals("Acessível", r.getValue("Rede").value)
        assertEquals("Sim", r.getValue("Contrato verificado").value)
        assertEquals("7812450", r.getValue("Bloco atual").value)
        assertEquals("12", r.getValue("Provas registradas").value)
        assertTrue(statusRows(healthy).none { it.warn })
        assertEquals(StatusSummary(true, "Blockchain no ar e todas as provas registradas"), statusSummary(healthy))
    }

    @Test
    fun `rede fora do ar aparece escrita e nao como traco neutro`() {
        val down = healthy.copy(reachable = false, contractVerified = false, currentBlock = null, pendingProofs = 3, registeredProofs = 9, registrationFailures = 4)
        val r = rows(down)
        assertEquals("Inacessível", r.getValue("Rede").value)
        assertTrue(r.getValue("Rede").warn)
        assertFalse("sem rede não dá para dizer nada sobre o contrato", r.containsKey("Contrato verificado"))
        assertFalse(r.containsKey("Bloco atual"))
        assertTrue(r.getValue("Provas pendentes").warn && r.getValue("Tentativas com falha").warn)
        assertEquals("Blockchain fora do ar", statusSummary(down).title)
        assertFalse(statusSummary(down).ok)
    }

    @Test
    fun `integracao desligada nao mostra linhas da rede`() {
        val off = BlockchainStatus(false, false, false, null, 5, 0, 5, 0)
        val labels = statusRows(off).map { it.label }
        assertEquals(listOf("Integração", "Provas registradas", "Provas pendentes", "Tentativas com falha"), labels)
        assertTrue(rows(off).getValue("Integração").warn)
        assertEquals("Integração desligada", statusSummary(off).title)
        assertFalse(statusSummary(off).ok)
    }

    @Test
    fun `rede responde mas sem contrato no endereco`() {
        val wrong = healthy.copy(contractVerified = false)
        assertEquals("Não", rows(wrong).getValue("Contrato verificado").value)
        assertTrue(rows(wrong).getValue("Contrato verificado").warn)
        assertTrue(statusSummary(wrong).detail!!.contains("não há contrato"))
        assertFalse(statusSummary(wrong).ok)
    }

    @Test
    fun `provas pendentes com a rede no ar concordam no singular e no plural`() {
        assertEquals("1 prova aguarda o registro.", statusSummary(healthy.copy(pendingProofs = 1)).detail)
        assertEquals("4 provas aguardam o registro.", statusSummary(healthy.copy(pendingProofs = 4)).detail)
    }
}
