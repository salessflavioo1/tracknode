package com.tracknode.app.domain

import com.google.zxing.EncodeHintType
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel
import com.google.zxing.qrcode.encoder.Encoder

/** Endereço público do produto: o que vai no QR e o que [parseScannedCode] e a página de verificação reconhecem. */
fun productPublicUrl(host: String, productId: String): String = "https://$host/v/${productId.lowercase()}"

/** Margem branca em volta do QR, em módulos: abaixo de 4 (o que a norma pede) alguns leitores falham. */
const val QR_QUIET_ZONE = 4

/** QR como matriz quadrada (true = módulo preto), já com a margem branca. */
class QrMatrix(val size: Int, private val dark: (x: Int, y: Int) -> Boolean) {
    operator fun get(x: Int, y: Int): Boolean = dark(x, y)
}

fun qrMatrix(text: String): QrMatrix {
    // Correção M: aguenta cerca de 15% da etiqueta suja ou riscada sem deixar o código denso demais.
    val code = Encoder.encode(text, ErrorCorrectionLevel.M, mapOf(EncodeHintType.CHARACTER_SET to "UTF-8")).matrix
    val inner = 0 until code.width
    return QrMatrix(code.width + 2 * QR_QUIET_ZONE) { x, y ->
        val cx = x - QR_QUIET_ZONE
        val cy = y - QR_QUIET_ZONE
        cx in inner && cy in inner && code[cx, cy].toInt() == 1
    }
}

/** "SKU · Lote X", como nas demais telas. */
fun Product.skuAndLot(): String = listOfNotNull(sku, lotCode?.let { "Lote $it" }).joinToString(" · ")
