package com.tracknode.app.domain

import com.tracknode.app.data.api.toRole
import com.tracknode.app.data.api.toSeal
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LabelsTest {
    @Test
    fun `selo adulterado diz quantos eventos falharam`() {
        val aviso = " Não confie nos dados deste produto."
        assertEquals("1 evento não confere com a prova registrada.$aviso", SealCopy.summary(Seal.TAMPERED, 1))
        assertEquals("3 eventos não conferem com a prova registrada.$aviso", SealCopy.summary(Seal.TAMPERED, 3))
        assertEquals("Os dados atuais não conferem com a prova registrada.$aviso", SealCopy.summary(Seal.TAMPERED, 0))
    }

    // Espelho de event.transitions e product.Status no back-end (docs/api.md).
    private val backendEventStatus = listOf("CREATED", "MANUFACTURED", "PICKED_UP", "IN_TRANSIT", "OUT_FOR_DELIVERY", "ARRIVED_AT_HUB", "STORED", "DELIVERED", "SOLD", "RETURNED", "CANCELLED")
    private val backendStages = listOf("ORIGIN", "TRANSPORT", "RECEIPT", "DELIVERY", "EXCEPTION")
    private val backendProductStatus = listOf("CREATED", "IN_PRODUCTION", "IN_TRANSIT", "IN_WAREHOUSE", "DELIVERED", "SOLD", "RETURNED", "CANCELLED")

    @Test
    fun `rotulos cobrem tudo o que o back-end emite`() {
        assertEquals(backendEventStatus.sorted(), EVENT_STATUS_LABEL.keys.sorted())
        assertEquals(backendStages.sorted(), STAGE_LABEL.keys.sorted())
        assertEquals(backendProductStatus.sorted(), PRODUCT_STATUS_LABEL.keys.sorted())
    }

    @Test
    fun `opcoes de status seguem a cadeia e a etapa do back-end`() {
        // "SOLD" já é exibido, mas só entra nas opções de registro com o desenho aprovado da fase 2 (docs/proposta-itens-e-posse.md).
        assertEquals(backendEventStatus - "SOLD", EVENT_STATUS_OPTIONS.map { it.status })
        val stageOf = mapOf(
            "CREATED" to "ORIGIN", "MANUFACTURED" to "ORIGIN", "PICKED_UP" to "TRANSPORT", "IN_TRANSIT" to "TRANSPORT",
            "OUT_FOR_DELIVERY" to "TRANSPORT", "ARRIVED_AT_HUB" to "RECEIPT", "STORED" to "RECEIPT",
            "DELIVERED" to "DELIVERY", "RETURNED" to "EXCEPTION", "CANCELLED" to "EXCEPTION",
        )
        EVENT_STATUS_OPTIONS.forEach { assertEquals(it.status, stageOf[it.status], it.stage) }
    }

    @Test
    fun `valor desconhecido aparece como veio`() {
        assertEquals("NOVA", STAGE_LABEL.labelOf("NOVA"))
        assertEquals("Recebimento · Chegou ao centro", eventTitle("RECEIPT", "ARRIVED_AT_HUB"))
    }

    @Test
    fun `cada selo tem palavra propria, nao so cor`() {
        val titles = Seal.entries.map { SealCopy.title(it) }
        assertEquals(Seal.entries.size, titles.toSet().size)
        assertEquals("Íntegro", SealCopy.title(Seal.INTACT))
        assertEquals("Prova pendente", SealCopy.title(Seal.PENDING))
        assertEquals("Adulterado", SealCopy.title(Seal.TAMPERED))
    }

    @Test
    fun `auditor nao escreve e so admin gerencia usuarios`() {
        assertTrue(Role.ADMIN.canWrite && Role.OPERATOR.canWrite)
        assertFalse(Role.AUDITOR.canWrite)
        assertTrue(Role.ADMIN.canManageUsers)
        assertFalse(Role.OPERATOR.canManageUsers || Role.AUDITOR.canManageUsers)
    }

    @Test
    fun `valores desconhecidos da API caem no lado seguro`() {
        assertEquals(Role.AUDITOR, "ROOT".toRole()) // menor privilégio
        assertEquals(Role.OPERATOR, "OPERATOR".toRole())
        assertEquals(Seal.PENDING, "VERDE".toSeal()) // nunca vira "íntegro" por engano
        assertEquals(Seal.TAMPERED, "TAMPERED".toSeal())
    }
}
