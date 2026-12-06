package com.tracknode.app.ui.scan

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

@Composable
fun ScanScreen(onOpenProduct: (String) -> Unit) {
    val vm = containerViewModel { ScanViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    val context = LocalContext.current

    var granted by remember { mutableStateOf(ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) }
    var asked by remember { mutableStateOf(false) }
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        granted = ok
        asked = true
    }
    // Pede ao entrar na aba (uma vez); se negar, o campo digitável continua funcionando.
    LaunchedEffect(Unit) { if (!granted) launcher.launch(Manifest.permission.CAMERA) }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Escanear")
        Column(Modifier.verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text("Aponte a câmera para o QR do TrackNode ou para o código de barras do produto.", color = MaterialTheme.colorScheme.onSurfaceVariant)
            if (granted) {
                CameraScanner(onCode = { raw -> vm.handle(raw, fromCamera = true, open = onOpenProduct) }, modifier = Modifier.fillMaxWidth().aspectRatio(1f))
            } else {
                Text("Sem acesso à câmera. Permita o uso da câmera para ler o QR ou digite o código abaixo.")
                if (asked) Button(onClick = { launcher.launch(Manifest.permission.CAMERA) }) { Text("Permitir câmera") }
            }
            if (s.searching) Text("Procurando o SKU…")
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            OutlinedTextField(s.typed, vm::onTyped, label = { Text("Ou digite o código do produto") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            Button(onClick = { vm.handle(s.typed, fromCamera = false, open = onOpenProduct) }, enabled = s.typed.isNotBlank() && !s.searching, modifier = Modifier.fillMaxWidth()) {
                Text("Abrir produto")
            }
        }
    }
}
