package com.tracknode.app.domain

import com.google.zxing.BinaryBitmap
import com.google.zxing.RGBLuminanceSource
import com.google.zxing.common.HybridBinarizer
import com.google.zxing.qrcode.QRCodeReader
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class ProductQrTest {
    private val id = "497dda07-0b41-4b12-88b7-111938e5b033"

    private fun read(m: QrMatrix, scale: Int = 4): String {
        val side = m.size * scale
        val px = IntArray(side * side) { i -> if (m[i % side / scale, i / side / scale]) 0x000000 else 0xFFFFFF }
        return QRCodeReader().decode(BinaryBitmap(HybridBinarizer(RGBLuminanceSource(side, side, px)))).text
    }

    @Test
    fun `o QR gerado leva ao produto quando lido pelo proprio app`() {
        val text = read(qrMatrix(productPublicUrl("hml.tracknode.example", id)))
        assertEquals("https://hml.tracknode.example/v/$id", text)
        assertEquals(ScannedCode.ProductId(id), parseScannedCode(text))
    }

    @Test
    fun `o id vai em minusculas, a forma canonica do servidor`() =
        assertEquals("https://h.example/v/$id", productPublicUrl("h.example", id.uppercase()))

    @Test
    fun `a margem branca em volta do QR nunca tem modulo preto`() {
        val m = qrMatrix(productPublicUrl("h.example", id))
        for (i in 0 until m.size) for (q in 0 until QR_QUIET_ZONE) {
            assertFalse(m[i, q] || m[q, i] || m[i, m.size - 1 - q] || m[m.size - 1 - q, i])
        }
    }

    @Test
    fun `sem lote a etiqueta mostra so o SKU`() {
        val p = Product(id, "Café", "CAF-1", null, null, null, "CREATED")
        assertEquals("CAF-1", p.skuAndLot())
        assertEquals("CAF-1 · Lote L1", p.copy(lotCode = "L1").skuAndLot())
    }

    @Test
    fun `o texto compartilhado leva o mesmo link do QR, sozinho na ultima linha`() {
        val url = productPublicUrl("h.example", id)
        val text = Product(id, "Café", "CAF-1", null, "L1", null, "CREATED").shareText(url)
        assertEquals("Café\nCAF-1 · Lote L1\n\nVerifique o histórico deste produto:\n$url", text)
        assertEquals(read(qrMatrix(url)), text.lines().last())
    }
}
