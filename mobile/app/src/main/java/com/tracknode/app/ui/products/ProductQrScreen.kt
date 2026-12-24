package com.tracknode.app.ui.products

import android.content.Context
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.BuildConfig
import com.tracknode.app.core.ProductLabels
import com.tracknode.app.core.toBitmap
import com.tracknode.app.domain.qrMatrix
import com.tracknode.app.domain.skuAndLot
import com.tracknode.app.ui.ProductQrViewModel
import com.tracknode.app.ui.QrState
import com.tracknode.app.ui.appContainer
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.common.ErrorWithRetry
import com.tracknode.app.ui.common.LoadingBox
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel
import kotlinx.coroutines.launch

@Composable
fun ProductQrScreen(productId: String, onBack: () -> Unit) {
    val vm = containerViewModel { ProductQrViewModel(it, productId, BuildConfig.QR_HOST) }
    val state by vm.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize()) {
        ScreenHeader("QR code", onBack)
        when (val s = state) {
            QrState.Loading -> LoadingBox()
            is QrState.Failed -> ErrorWithRetry(s.message, vm::load)
            is QrState.Ready -> QrContent(s)
        }
    }
}

@Composable
private fun QrContent(s: QrState.Ready) {
    val labels = appContainer().labels
    val activity = LocalContext.current
    val scope = rememberCoroutineScope()
    val scheme = MaterialTheme.colorScheme
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }

    fun run(failure: String, action: suspend ProductLabels.(Context) -> Boolean) {
        busy = true
        error = null
        scope.launch {
            try {
                if (!labels.action(activity)) error = failure
            } finally {
                busy = false
            }
        }
    }

    Column(
        Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp), horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        // Fundo branco também no tema escuro: QR invertido não é lido por todo leitor.
        Surface(Modifier.fillMaxWidth(), color = Color.White, shape = RoundedCornerShape(16.dp), border = BorderStroke(1.dp, scheme.outlineVariant)) {
            Column(Modifier.padding(16.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(6.dp)) {
                val qr = remember(s.url) { qrMatrix(s.url).toBitmap().asImageBitmap() }
                Image(qr, contentDescription = "QR code de ${s.product.name}", modifier = Modifier.size(264.dp), filterQuality = FilterQuality.None)
                Text(s.product.name, color = LabelInk, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold, textAlign = TextAlign.Center)
                Text(s.product.skuAndLot(), color = LabelInkSoft, style = MaterialTheme.typography.bodyMedium, textAlign = TextAlign.Center)
            }
        }
        Text(
            "Quem escanear abre a página pública de verificação deste produto.",
            style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant, textAlign = TextAlign.Center,
        )
        Text(
            s.url.removePrefix("https://"), style = MaterialTheme.typography.bodySmall, fontFamily = FontFamily.Monospace,
            color = scheme.onSurfaceVariant, textAlign = TextAlign.Center,
        )
        Button(
            onClick = { run("Não foi possível compartilhar a etiqueta neste aparelho.") { share(it, s.product, s.url) } },
            enabled = !busy, modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
        ) { IconLabel(AppIcons.Share, "Compartilhar etiqueta") }
        OutlinedButton(
            onClick = { run("Este aparelho não tem serviço de impressão.") { print(it, s.product, s.url) } },
            enabled = !busy, modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
        ) { IconLabel(AppIcons.Print, "Imprimir") }
        error?.let { Text(it, color = scheme.error, textAlign = TextAlign.Center) }
    }
}

// Texto da etiqueta: fica sobre branco nos dois temas, então não segue as cores do tema.
private val LabelInk = Color(0xFF0F172A)
private val LabelInkSoft = Color(0xFF475569)

@Composable
private fun IconLabel(icon: ImageVector, text: String) {
    Icon(icon, contentDescription = null, modifier = Modifier.size(20.dp))
    Spacer(Modifier.width(8.dp))
    Text(text)
}
