package com.tracknode.app.ui.scan

import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.Alignment
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.clip
import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.ui.ScanViewModel
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel

/** [visitor]: cliente ou sem conta, que só leem o QR. [onInvite] nulo: quem não pode receber um item vê o motivo. */
@Composable
fun ScanScreen(onOpenProduct: (String) -> Unit, onBack: (() -> Unit)? = null, visitor: Boolean = onBack != null, onInvite: ((String) -> Unit)? = null) {
    val vm = containerViewModel { ScanViewModel(it, visitor) }
    val s by vm.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Escanear", onBack, large = onBack == null)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            Text(if (onInvite != null) "Aponte a câmera para o QR da etiqueta ou de um convite." else if (visitor) "Aponte a câmera para o QR da etiqueta." else "Aponte a câmera para o QR do TrackNode ou para o código de barras do item.", color = MaterialTheme.colorScheme.onSurfaceVariant)
            CameraAccess(denied = if (visitor) "Sem acesso à câmera. Permita o uso da câmera para ler o QR." else "Sem acesso à câmera. Permita o uso da câmera para ler o QR ou digite o código abaixo.") {
                Box(Modifier.fillMaxWidth().aspectRatio(1f).clip(RoundedCornerShape(20.dp)), contentAlignment = Alignment.Center) {
                    CameraScanner(onCode = { raw -> vm.handle(raw, fromCamera = true, invite = onInvite, open = onOpenProduct) }, modifier = Modifier.fillMaxSize())
                    Canvas(Modifier.fillMaxSize(0.58f)) { drawCorners() }
                }
            }
            if (s.searching) Text("Procurando o código…")
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            if (!visitor) OutlinedTextField(s.typed, vm::onTyped, label = { Text("Ou digite o código do item") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            if (!visitor) Button(onClick = { vm.handle(s.typed, fromCamera = false, open = onOpenProduct) }, enabled = s.typed.isNotBlank() && !s.searching, modifier = Modifier.fillMaxWidth().height(52.dp)) {
                Text("Abrir item")
            }
        }
    }
}

/** Mostra [content] com a permissão da câmera. Pede uma vez ao entrar; se negarem, diz [denied] e oferece pedir de novo. */
@Composable
fun CameraAccess(denied: String = "Sem acesso à câmera. Permita o uso da câmera para ler os QRs.", content: @Composable () -> Unit) {
    val context = LocalContext.current
    var granted by remember { mutableStateOf(ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) }
    var asked by remember { mutableStateOf(false) }
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        granted = ok
        asked = true
    }
    LaunchedEffect(Unit) { if (!granted) launcher.launch(Manifest.permission.CAMERA) }
    if (granted) content() else Column(Modifier.padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(denied)
        if (asked) Button(onClick = { launcher.launch(Manifest.permission.CAMERA) }) { Text("Permitir câmera") }
    }
}

/** Quatro cantos arredondados que mostram onde pôr o código. Só enfeite: a leitura usa a imagem inteira. */
private fun DrawScope.drawCorners() {
    val arm = size.width * 0.28f
    val r = 20.dp.toPx()
    val w = size.width
    val h = size.height
    val corners = Path().apply {
        moveTo(0f, arm); lineTo(0f, r); quadraticTo(0f, 0f, r, 0f); lineTo(arm, 0f)
        moveTo(w - arm, 0f); lineTo(w - r, 0f); quadraticTo(w, 0f, w, r); lineTo(w, arm)
        moveTo(w, h - arm); lineTo(w, h - r); quadraticTo(w, h, w - r, h); lineTo(w - arm, h)
        moveTo(arm, h); lineTo(r, h); quadraticTo(0f, h, 0f, h - r); lineTo(0f, h - arm)
    }
    drawPath(corners, Color.White, style = Stroke(width = 4.dp.toPx(), cap = StrokeCap.Round))
}
