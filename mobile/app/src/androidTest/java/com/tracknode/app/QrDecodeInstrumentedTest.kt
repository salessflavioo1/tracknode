package com.tracknode.app

import android.graphics.Bitmap
import android.graphics.Color
import com.google.android.gms.tasks.Tasks
import com.google.mlkit.vision.common.InputImage
import com.google.zxing.BarcodeFormat
import com.google.zxing.MultiFormatWriter
import com.tracknode.app.core.productLabelBitmap
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.ScannedCode
import com.tracknode.app.domain.parseScannedCode
import com.tracknode.app.domain.productPublicUrl
import com.tracknode.app.ui.scan.newBarcodeScanner
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.concurrent.TimeUnit

/**
 * O que o emulador não consegue com a câmera (só entrega imagem sintética), este teste cobre sem ela:
 * gera um código de verdade, passa pelo MESMO leitor de produção (ML Kit) e confere o que o app entenderia.
 */
class QrDecodeInstrumentedTest {
    private val scanner = newBarcodeScanner()
    private val id = "497dda07-0b41-4b12-88b7-111938e5b033"

    @After
    fun close() = scanner.close()

    private fun render(text: String, format: BarcodeFormat, w: Int = 640, h: Int = 640): Bitmap {
        val matrix = MultiFormatWriter().encode(text, format, w, h)
        val bmp = Bitmap.createBitmap(matrix.width, matrix.height, Bitmap.Config.ARGB_8888)
        for (x in 0 until matrix.width) for (y in 0 until matrix.height) bmp.setPixel(x, y, if (matrix[x, y]) Color.BLACK else Color.WHITE)
        return bmp
    }

    private fun read(bmp: Bitmap): List<String> =
        Tasks.await(scanner.process(InputImage.fromBitmap(bmp, 0)), 60, TimeUnit.SECONDS).mapNotNull { it.rawValue }

    @Test
    fun qrImpressoNoProdutoAbreOProduto() {
        val url = "https://hml.tracknode.example/v/$id"

        val raw = read(render(url, BarcodeFormat.QR_CODE)).single()

        assertEquals(url, raw)
        assertEquals(ScannedCode.ProductId(id), parseScannedCode(raw))
    }

    @Test
    fun etiquetaGeradaPeloAppELida() {
        val product = Product(id, "Café Especial 250 g com um nome comprido que ocupa mais de uma linha", "CAF-250-001", null, "L-2026-12", null, "CREATED")

        val raw = read(productLabelBitmap(product, productPublicUrl("hml.tracknode.example", id))).single()

        assertEquals(ScannedCode.ProductId(id), parseScannedCode(raw))
    }

    @Test
    fun qrComUuidPuroTambemAbre() {
        val raw = read(render(id, BarcodeFormat.QR_CODE)).single()
        assertEquals(ScannedCode.ProductId(id), parseScannedCode(raw))
    }

    @Test
    fun qrDeOutroLugarNaoViraProduto() {
        val raw = read(render("https://example.com/promocao-natal", BarcodeFormat.QR_CODE)).single()
        assertTrue("vira busca por SKU, que o servidor responde com 'não reconhecido'", parseScannedCode(raw) is ScannedCode.Sku)
    }

    @Test
    fun codigoDeBarrasEan13ViraBuscaPorSku() {
        // 12 dígitos: o zxing acrescenta o dígito verificador, como numa etiqueta real
        val raw = read(render("789100020001", BarcodeFormat.EAN_13, 800, 300)).single()

        assertEquals(13, raw.length)
        assertTrue(raw.startsWith("789100020001"))
        assertEquals(ScannedCode.Sku(raw), parseScannedCode(raw))
    }

    @Test
    fun imagemSemCodigoNaoLeNada() {
        val blank = Bitmap.createBitmap(640, 640, Bitmap.Config.ARGB_8888).apply { eraseColor(Color.WHITE) }
        assertTrue(read(blank).isEmpty())
    }
}
