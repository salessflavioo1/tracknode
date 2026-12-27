package com.tracknode.app.core

import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Typeface
import android.text.Layout
import android.text.StaticLayout
import android.text.TextPaint
import android.text.TextUtils
import androidx.core.content.FileProvider
import androidx.print.PrintHelper
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.QrMatrix
import com.tracknode.app.domain.qrMatrix
import com.tracknode.app.domain.shareText
import com.tracknode.app.domain.skuAndLot
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.File
import java.io.IOException

/** [scale] pixels por módulo, sem suavizar: borda borrada atrapalha a leitura. */
fun QrMatrix.toBitmap(scale: Int = 1): Bitmap {
    val side = size * scale
    val pixels = IntArray(side * side) { i -> if (this[i % side / scale, i / side / scale]) Color.BLACK else Color.WHITE }
    return Bitmap.createBitmap(pixels, side, side, Bitmap.Config.ARGB_8888)
}

private const val LABEL_WIDTH = 1000
private const val LABEL_PADDING = 40

/** Etiqueta para compartilhar e imprimir: QR, nome, SKU e lote, sempre preto no branco. */
fun productLabelBitmap(product: Product, url: String): Bitmap {
    val matrix = qrMatrix(url)
    val textWidth = LABEL_WIDTH - 2 * LABEL_PADDING
    val qr = matrix.toBitmap(scale = textWidth / matrix.size)
    val name = centered(product.name, 56f, Typeface.DEFAULT_BOLD, textWidth)
    val code = centered(product.skuAndLot(), 40f, Typeface.DEFAULT, textWidth)
    val qrTop = LABEL_PADDING
    val nameTop = qrTop + qr.height
    val codeTop = nameTop + name.height + 12
    val label = Bitmap.createBitmap(LABEL_WIDTH, codeTop + code.height + LABEL_PADDING, Bitmap.Config.ARGB_8888)
    Canvas(label).apply {
        drawColor(Color.WHITE)
        drawBitmap(qr, ((LABEL_WIDTH - qr.width) / 2).toFloat(), qrTop.toFloat(), null)
        drawAt(name, nameTop)
        drawAt(code, codeTop)
    }
    return label
}

private fun centered(text: String, size: Float, face: Typeface, width: Int): StaticLayout {
    val paint = TextPaint(TextPaint.ANTI_ALIAS_FLAG).apply { textSize = size; typeface = face; color = Color.BLACK }
    return StaticLayout.Builder.obtain(text, 0, text.length, paint, width)
        .setAlignment(Layout.Alignment.ALIGN_CENTER).setMaxLines(3).setEllipsize(TextUtils.TruncateAt.END).build()
}

private fun Canvas.drawAt(text: StaticLayout, top: Int) {
    save()
    translate(LABEL_PADDING.toFloat(), top.toFloat())
    text.draw(this)
    restore()
}

/** Imagem da etiqueta em arquivo e as saídas dela (compartilhar e imprimir). */
class ProductLabels(private val context: Context) {
    private val dir get() = File(context.cacheDir, "etiquetas")

    /** Abre o compartilhamento do Android. Falso: não deu para gravar a imagem ou não há app que a receba. */
    suspend fun share(activity: Context, product: Product, url: String): Boolean {
        val file = withContext(Dispatchers.IO) {
            try {
                dir.mkdirs()
                File(dir, "etiqueta-${product.id}.png").also { f ->
                    f.outputStream().use { productLabelBitmap(product, url).compress(Bitmap.CompressFormat.PNG, 100, it) }
                }
            } catch (_: IOException) {
                null
            }
        } ?: return false
        val uri = FileProvider.getUriForFile(context, "${context.packageName}.etiquetas", file)
        val send = Intent(Intent.ACTION_SEND).setType("image/png")
            .putExtra(Intent.EXTRA_STREAM, uri)
            // Vira a legenda da imagem: quem recebe no próprio celular não tem como escanear o QR, mas toca no link.
            .putExtra(Intent.EXTRA_TEXT, product.shareText(url))
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        send.clipData = ClipData.newRawUri(null, uri) // leva a permissão de leitura e a miniatura à folha de compartilhamento
        return try {
            activity.startActivity(Intent.createChooser(send, "Compartilhar etiqueta"))
            true
        } catch (_: ActivityNotFoundException) {
            false
        }
    }

    /** Falso: o aparelho não tem serviço de impressão. [activity] precisa ser a Activity (exigência do Android). */
    suspend fun print(activity: Context, product: Product, url: String): Boolean {
        if (!PrintHelper.systemSupportsPrint()) return false
        val label = withContext(Dispatchers.Default) { productLabelBitmap(product, url) }
        PrintHelper(activity).apply {
            scaleMode = PrintHelper.SCALE_MODE_FIT
            colorMode = PrintHelper.COLOR_MODE_MONOCHROME
        }.printBitmap("Etiqueta ${product.sku}", label)
        return true
    }

    /** Ao trocar de conta ou sair, a etiqueta (nome, SKU e lote) também sai do aparelho. */
    suspend fun clear() = withContext(Dispatchers.IO) { dir.deleteRecursively() }
}
