package com.tracknode.app.ui.products

import com.tracknode.app.ui.common.appChipBorder
import com.tracknode.app.ui.common.appChipColors
import androidx.compose.material3.Icon
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Info
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import com.tracknode.app.ui.common.SectionLabel
import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.Button
import androidx.compose.material3.Checkbox
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.core.LocationReader
import com.tracknode.app.domain.EVENT_STATUS_LABEL
import com.tracknode.app.domain.EVENT_STATUS_OPTIONS
import com.tracknode.app.domain.STAGE_LABEL
import com.tracknode.app.domain.labelOf
import com.tracknode.app.ui.EventDone
import com.tracknode.app.ui.NewEventViewModel
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
fun NewEventScreen(productId: String, onBack: () -> Unit, onDone: (queued: Boolean) -> Unit) {
    val vm = containerViewModel { NewEventViewModel(it, productId) }
    val s by vm.state.collectAsStateWithLifecycle()
    val done by vm.done.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    LaunchedEffect(done) {
        when (done) {
            EventDone.Sent -> onDone(false)
            EventDone.Queued -> onDone(true)
            null -> Unit
        }
    }

    fun hasLocationPermission() = listOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION)
        .any { ContextCompat.checkSelfPermission(context, it) == PackageManager.PERMISSION_GRANTED }

    val permissionLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) { grants ->
        val granted = grants.values.any { it }
        vm.edit { it.copy(attachLocation = granted, locationDenied = !granted) }
    }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Registrar evento", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            EVENT_STATUS_OPTIONS.groupBy { it.stage }.forEach { (stage, options) ->
                SectionLabel(STAGE_LABEL.labelOf(stage), Modifier.padding(top = 8.dp))
                androidx.compose.foundation.layout.FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    options.forEach { o ->
                        FilterChip(
                            selected = s.status == o.status, shape = RoundedCornerShape(10.dp), colors = appChipColors(), border = appChipBorder(s.status == o.status), onClick = { vm.edit { it.copy(status = o.status) } }, label = { Text(EVENT_STATUS_LABEL.labelOf(o.status)) },
                            // O ✓ marca a seleção por forma, não só por cor (como no protótipo).
                            leadingIcon = if (s.status == o.status) { { androidx.compose.material3.Icon(androidx.compose.material.icons.Icons.Filled.Check, contentDescription = "Selecionado") } } else null,
                        )
                    }
                }
            }
            OutlinedTextField(s.location, { v -> vm.edit { it.copy(location = v) } }, label = { Text("Local") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            Row(verticalAlignment = Alignment.CenterVertically) {
                Checkbox(
                    checked = s.attachLocation,
                    onCheckedChange = { want ->
                        when {
                            !want -> vm.edit { it.copy(attachLocation = false, locationDenied = false) }
                            hasLocationPermission() -> vm.edit { it.copy(attachLocation = true, locationDenied = false) }
                            else -> permissionLauncher.launch(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION))
                        }
                    },
                )
                Text("Anexar minha localização")
            }
            if (s.locationDenied) Text("Sem permissão de localização: o evento será registrado sem ela.", color = MaterialTheme.colorScheme.error)
            OutlinedTextField(s.description, { v -> vm.edit { it.copy(description = v) } }, label = { Text("Descrição") }, minLines = 3, modifier = Modifier.fillMaxWidth())
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(
                enabled = s.canSubmit && !s.locating,
                modifier = Modifier.fillMaxWidth().height(52.dp),
                onClick = {
                    scope.launch {
                        // O GPS pode demorar ou falhar: o evento NUNCA espera por ele além do tempo-limite.
                        val coords = if (s.attachLocation && hasLocationPermission()) {
                            vm.edit { it.copy(locating = true) }
                            LocationReader(context).current().also { vm.edit { st -> st.copy(locating = false) } }
                        } else {
                            null
                        }
                        vm.submit(coords)
                    }
                },
            ) { Text(if (s.locating) "Obtendo localização…" else if (s.saving) "Registrando…" else "Registrar") }
            Row(Modifier.padding(horizontal = 4.dp, vertical = 2.dp), horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.Top) {
                Icon(Icons.Filled.Info, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                Text(
                    "Sem conexão? O evento entra na fila e é enviado quando a rede voltar. A prova na blockchain é registrada depois, sem travar o seu trabalho.",
                    style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}
