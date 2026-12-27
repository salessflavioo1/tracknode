package com.tracknode.app.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ExplorerTest {
    private val tx = "0x" + "aB".repeat(32)

    @Test
    fun `cada rede leva ao seu Etherscan`() {
        assertEquals("https://sepolia.etherscan.io/tx/$tx", txExplorerUrl(11_155_111, tx))
        assertEquals("https://etherscan.io/tx/$tx", txExplorerUrl(1, tx))
    }

    @Test
    fun `sem link com rede desconhecida, prova pendente ou texto que nao e transacao`() {
        assertNull(txExplorerUrl(null, tx))
        assertNull(txExplorerUrl(1337, tx))
        assertNull(txExplorerUrl(1, null))
        assertNull(txExplorerUrl(1, "$tx/../../address"))
        assertNull(txExplorerUrl(1, tx.dropLast(1)))
    }
}
