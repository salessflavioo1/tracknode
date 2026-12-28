package com.tracknode.app.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class OwnershipTest {
    private val item = Product("p1", "Jaqueta X", "JAQX-0007", null, null, null, "SOLD", serialNumber = 7, editionSize = 50)

    @Test
    fun `codigo aceita minusculas, tracos e espacos, e para em 12`() {
        assertEquals("K7QM4XRT9BWE", cleanSecretCode(" k7qm-4xrt 9bwe"))
        assertEquals("K7QM4XRT9BWE", cleanSecretCode("K7QM-4XRT-9BWE-SOBRA"))
        assertEquals("AB", cleanSecretCode("á a\nb"))
    }

    @Test
    fun `tracos aparecem a cada quatro`() {
        assertEquals("", groupedSecretCode(""))
        assertEquals("K7QM", groupedSecretCode("K7QM"))
        assertEquals("K7QM-4", groupedSecretCode("K7QM4"))
        assertEquals("K7QM-4XRT-9BWE", groupedSecretCode("K7QM4XRT9BWE"))
    }

    @Test
    fun `o QR do convite volta como convite, e so ele`() {
        assertEquals(ScannedCode.Invite("K7QM4XRT9BWE"), parseScannedCode(inviteQrText("K7QM-4XRT-9BWE")))
        listOf("tracknode:transfer:", "tracknode:transfer:K7QM", "tracknode:transfer:K7QM-4XRT-9BWE-1", "K7QM-4XRT-9BWE", "https://x.example/tracknode:transfer:K7QM-4XRT-9BWE")
            .forEach { assertNull(it, parseInvite(it)) }
    }

    @Test
    fun `mensagem do convite leva o item, o codigo e a validade`() {
        val text = inviteMessage(item, "K7QM-4XRT-9BWE", "29 dez, 18:40")
        assertTrue(text.contains("Jaqueta X, 7 de 50") && text.contains("K7QM-4XRT-9BWE") && text.contains("29 dez, 18:40"))
    }

    @Test
    fun `aviso diz a palavra certa`() {
        assertEquals("O dono avisou que este item foi roubado", OwnerNotice.STOLEN.title())
        assertEquals("O dono avisou que este item foi perdido", OwnerNotice.LOST.title())
        assertEquals("Café", Product("p", "Café", "1", null, null, null, "SOLD").fullTitle())
    }
}
