package com.tracknode.app.ui

import com.tracknode.app.domain.BlockchainStatus
import com.tracknode.app.ui.home.statusHeadline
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
        assertEquals("Ligada", r.getValue("Integração").value)
        assertEquals("Acessível", r.getValue("Rede").value)
        assertEquals("Sim", r.getValue("Contrato verificado").value)
        assertEquals("7812450", r.getValue("Bloco atual").value)
        assertEquals("12", r.getValue("Provas registradas").value)
        assertTrue(statusRows(healthy).none { it.warn })
        assertEquals("Blockchain no ar e todas as provas registradas.", statusHeadline(healthy))
    }

    @Test
    fun `rede fora do ar aparece escrita e nao como traco neutro`() {
        val down = healthy.copy(reachable = false, contractVerified = false, currentBlock = null, pendingProofs = 3, registeredProofs = 9, registrationFailures = 4)
        val r = rows(down)
        assertEquals("Fora do ar", r.getValue("Rede").value)
        assertTrue(r.getValue("Rede").warn)
        assertEquals("—", r.getValue("Contrato verificado").value)
        assertFalse("sem rede não dá para dizer que o contrato é inválido", r.getValue("Contrato verificado").warn)
        assertEquals("—", r.getValue("Bloco atual").value)
        assertTrue(r.getValue("Provas pendentes").warn && r.getValue("Tentativas com falha").warn)
        assertTrue(statusHeadline(down).startsWith("Blockchain fora do ar"))
    }

    @Test
    fun `integracao desligada nao mostra linhas da rede`() {
        val off = BlockchainStatus(false, false, false, null, 5, 0, 5, 0)
        val labels = statusRows(off).map { it.label }
        assertEquals(listOf("Integração", "Provas registradas", "Provas pendentes", "Tentativas com falha"), labels)
        assertTrue(rows(off).getValue("Integração").warn)
        assertTrue(statusHeadline(off).startsWith("Integração desligada"))
    }

    @Test
    fun `rede responde mas sem contrato no endereco`() {
        val wrong = healthy.copy(contractVerified = false)
        assertEquals("Não", rows(wrong).getValue("Contrato verificado").value)
        assertTrue(rows(wrong).getValue("Contrato verificado").warn)
        assertTrue(statusHeadline(wrong).contains("não há contrato"))
    }

    @Test
    fun `provas pendentes com a rede no ar concordam no singular e no plural`() {
        assertEquals("Blockchain no ar. 1 prova aguarda o registro.", statusHeadline(healthy.copy(pendingProofs = 1)))
        assertEquals("Blockchain no ar. 4 provas aguardam o registro.", statusHeadline(healthy.copy(pendingProofs = 4)))
    }
}
