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
    private val backendEventStatus = listOf("CREATED", "MANUFACTURED", "PICKED_UP", "IN_TRANSIT", "OUT_FOR_DELIVERY", "ARRIVED_AT_HUB", "STORED", "DELIVERED", "SOLD", "RETURNED", "CANCELLED", "CLAIMED", "TRANSFERRED")
    private val backendStages = listOf("ORIGIN", "TRANSPORT", "RECEIPT", "DELIVERY", "EXCEPTION", "OWNERSHIP")
    private val backendProductStatus = listOf("CREATED", "IN_PRODUCTION", "IN_TRANSIT", "IN_WAREHOUSE", "DELIVERED", "SOLD", "RETURNED", "CANCELLED")

    @Test
    fun `rotulos cobrem tudo o que o back-end emite`() {
        assertEquals(backendEventStatus.sorted(), EVENT_STATUS_LABEL.keys.sorted())
        assertEquals(backendStages.sorted(), STAGE_LABEL.keys.sorted())
        assertEquals(backendProductStatus.sorted(), PRODUCT_STATUS_LABEL.keys.sorted())
    }

    @Test
    fun `valor desconhecido aparece como veio`() {
        assertEquals("NOVA", STAGE_LABEL.labelOf("NOVA"))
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
        assertFalse(Role.AUDITOR.canWrite || Role.CUSTOMER.canWrite)
        assertTrue(Role.ADMIN.canManageUsers)
        assertFalse(Role.OPERATOR.canManageUsers || Role.AUDITOR.canManageUsers || Role.CUSTOMER.canManageUsers)
    }

    @Test
    fun `valores desconhecidos da API caem no lado seguro`() {
        assertEquals(Role.AUDITOR, "ROOT".toRole()) // menor privilégio
        assertEquals(Role.OPERATOR, "OPERATOR".toRole())
        assertEquals(Role.CUSTOMER, "CUSTOMER".toRole())
        assertEquals(Seal.PENDING, "VERDE".toSeal()) // nunca vira "íntegro" por engano
        assertEquals(Seal.TAMPERED, "TAMPERED".toSeal())
    }
}
