package com.tracknode.app.ui.products

import com.tracknode.app.ui.common.appChipBorder
import com.tracknode.app.ui.common.appChipColors
import androidx.compose.material3.Icon
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Info
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.Spacer
import androidx.compose.material3.TextButton
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.foundation.shape.RoundedCornerShape
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.currentCompany
import com.tracknode.app.ui.EventTarget
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.numberText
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
import com.tracknode.app.ui.EventDone
import com.tracknode.app.ui.NewEventViewModel
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
fun NewEventScreen(productIds: List<String>, onBack: () -> Unit, onDone: (queued: Boolean) -> Unit) {
    val vm = containerViewModel { NewEventViewModel(it, productIds) }
    val s by vm.state.collectAsStateWithLifecycle()
    val done by vm.done.collectAsStateWithLifecycle()
    val target by vm.target.collectAsStateWithLifecycle()
    val company = currentCompany()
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
        ScreenHeader("Registrar etapa", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            targetText(target, company)?.let { Text(it, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            androidx.compose.foundation.layout.FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                company.offeredStages.forEach { status ->
                    val selected = s.status == status
                    FilterChip(
                        selected = selected, shape = RoundedCornerShape(10.dp), colors = appChipColors(), border = appChipBorder(selected),
                        onClick = { vm.edit { it.copy(status = status) } }, label = { Text(company.stageLabel(status)) },
                        // O ✓ marca a seleção por forma, não só por cor.
                        leadingIcon = if (selected) { { Icon(Icons.Filled.Check, contentDescription = "Selecionado") } } else null,
                    )
                }
            }
            if (s.status == "CANCELLED") Text("Cancelar é definitivo: o item não recebe mais nenhuma etapa e o número não volta.", color = MaterialTheme.colorScheme.error)
            OutlinedTextField(s.location, { v -> vm.edit { it.copy(location = v) } }, label = { Text("Local") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            TextButton(
                onClick = {
                    when {
                        s.attachLocation -> vm.edit { it.copy(attachLocation = false, locationDenied = false) }
                        hasLocationPermission() -> vm.edit { it.copy(attachLocation = true, locationDenied = false) }
                        else -> permissionLauncher.launch(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION))
                    }
                },
                contentPadding = PaddingValues(horizontal = 4.dp),
                modifier = Modifier.semantics { stateDescription = if (s.attachLocation) "Ligado" else "Desligado" },
            ) {
                Icon(if (s.attachLocation) Icons.Filled.Check else AppIcons.Pin, contentDescription = null, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Text(if (s.attachLocation) "Minha localização vai junto" else "Anexar minha localização")
            }
            if (s.locationDenied) Text("Sem permissão de localização: o evento será registrado sem ela.", color = MaterialTheme.colorScheme.error)
            OutlinedTextField(s.description, { v -> vm.edit { it.copy(description = v) } }, label = { Text("Descrição (opcional)") }, modifier = Modifier.fillMaxWidth())
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(
                enabled = s.canSubmit && !s.locating,
                modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp),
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
            ) { Text(if (s.locating) "Obtendo localização…" else if (s.saving) "Registrando…" else registerLabel(target, s.status?.let(company::stageLabel)), textAlign = TextAlign.Center) }
            Row(Modifier.padding(horizontal = 4.dp, vertical = 2.dp), horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.Top) {
                Icon(Icons.Filled.Info, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                Text(
                    "Sem internet, fica guardado no aparelho e vai sozinho depois.",
                    style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

/** "Jaqueta X, 22 de 50. Agora: A caminho." Nulo enquanto o item não carregou. */
internal fun targetText(target: EventTarget, company: Company): String? = when (target) {
    is EventTarget.Many -> "A mesma etapa para ${target.count} itens."
    is EventTarget.One -> target.product?.let { p -> "${listOfNotNull(p.name, p.numberText()).joinToString(", ")}. Agora: ${company.stageOf(p)}." }
}

internal fun registerLabel(target: EventTarget, stage: String?): String {
    val action = if (target is EventTarget.Many) "Registrar em ${target.count} itens" else "Registrar"
    return if (stage == null) action else "$action: $stage"
}
