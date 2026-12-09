package com.tracknode.app.ui.home

import androidx.compose.ui.graphics.Color
import androidx.compose.foundation.isSystemInDarkTheme
import com.tracknode.app.ui.theme.SealColors
import com.tracknode.app.ui.common.AppIcons
import androidx.compose.material3.Icon
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.ui.HomeViewModel
import com.tracknode.app.ui.common.BrandWordmark
import com.tracknode.app.ui.ChainState
import com.tracknode.app.ui.common.ErrorWithRetry
import com.tracknode.app.ui.common.LoadingBox
import com.tracknode.app.ui.common.SectionLabel
import androidx.compose.material3.HorizontalDivider
import androidx.compose.ui.Alignment
import com.tracknode.app.ui.containerViewModel

@Composable
fun HomeScreen(email: String, roleLabel: String) {
    val vm = containerViewModel { HomeViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { vm.refresh() }

    Column(
        Modifier.fillMaxSize().statusBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(24.dp),
    ) {
        BrandWordmark()

        when (val chain = state.chain) {
            ChainState.Loading -> LoadingBox()
            is ChainState.Failed -> ErrorWithRetry(chain.message, vm::refresh)
            is ChainState.Loaded -> {
                val summary = statusSummary(chain.status)
                // No escuro, o verde do selo não tem contraste como texto: usa um tom mais claro.
                val okTone = if (isSystemInDarkTheme()) Color(0xFF4ADE80) else SealColors.Intact
                val tone = if (summary.ok) okTone else MaterialTheme.colorScheme.tertiary
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Box(Modifier.size(10.dp).background(tone, CircleShape))
                        Text(if (!summary.ok) "Atenção" else if (chain.status.pendingProofs > 0) "Registrando provas" else "Tudo em dia", color = tone, style = MaterialTheme.typography.titleSmall)
                    }
                    Text(summary.title, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
                    summary.detail?.let { Text(it, style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant) }
                }
                Column {
                    SectionLabel("Blockchain", Modifier.padding(bottom = 8.dp))
                    statusRows(chain.status).forEach { row ->
                        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                        Row(Modifier.fillMaxWidth().padding(vertical = 11.dp), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                            Text(row.label, style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            Text(
                                row.value, style = MaterialTheme.typography.bodyLarge, fontWeight = FontWeight.SemiBold,
                                color = if (row.warn) MaterialTheme.colorScheme.tertiary else MaterialTheme.colorScheme.onSurface,
                            )
                        }
                    }
                    HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SectionLabel("Envio de eventos")
            val waiting = state.pendingEvents
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon(
                    if (waiting == 0) AppIcons.CircleCheck else AppIcons.Clock, null, modifier = Modifier.size(22.dp),
                    tint = if (waiting == 0) SealColors.Intact else MaterialTheme.colorScheme.tertiary,
                )
                Text(
                    if (waiting == 0) "Nenhum evento aguardando envio" else "$waiting ${if (waiting == 1) "evento aguardando" else "eventos aguardando"} envio",
                    style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f),
                )
                if (waiting > 0) Button(onClick = { vm.syncNow(); vm.refresh() }) { Text("Enviar agora") }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionLabel("Conta")
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Surface(color = MaterialTheme.colorScheme.primaryContainer, shape = CircleShape, modifier = Modifier.size(40.dp)) {
                    Box(contentAlignment = Alignment.Center) { Text(email.take(1).uppercase(), style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.onPrimaryContainer) }
                }
                Column {
                    Text(email, style = MaterialTheme.typography.bodyLarge)
                    Text(roleLabel, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }
    }
}
