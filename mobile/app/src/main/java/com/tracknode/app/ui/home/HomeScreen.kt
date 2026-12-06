package com.tracknode.app.ui.home

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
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
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel

@Composable
fun HomeScreen(email: String, roleLabel: String) {
    val vm = containerViewModel { HomeViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { vm.refresh() }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Início")
        Column(Modifier.verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            BrandWordmark()
            Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text("Conta", style = MaterialTheme.typography.titleMedium)
                    Text(email)
                    Text(roleLabel, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
            Text("Blockchain", style = MaterialTheme.typography.titleLarge)
            Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    when (val chain = state.chain) {
                        ChainState.Loading -> LoadingBox()
                        is ChainState.Failed -> ErrorWithRetry(chain.message, vm::refresh)
                        is ChainState.Loaded -> {
                            Text(statusHeadline(chain.status), style = MaterialTheme.typography.bodyMedium)
                            statusRows(chain.status).forEach { row ->
                                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = androidx.compose.ui.Alignment.CenterVertically) {
                                    Text(row.label, style = MaterialTheme.typography.bodyMedium)
                                    Text(
                                        row.value, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold,
                                        color = if (row.warn) MaterialTheme.colorScheme.tertiary else MaterialTheme.colorScheme.onSurface,
                                    )
                                }
                            }
                        }
                    }
                }
            }
            Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("Envio de eventos", style = MaterialTheme.typography.titleMedium)
                    if (state.pendingEvents == 0) {
                        Text("Nenhum evento aguardando envio.")
                    } else {
                        Text(
                            "${state.pendingEvents} ${if (state.pendingEvents == 1) "evento aguardando" else "eventos aguardando"} envio. Eles saem sozinhos quando houver conexão.",
                            color = MaterialTheme.colorScheme.tertiary,
                        )
                        Button(onClick = { vm.syncNow(); vm.refresh() }) { Text("Enviar agora") }
                    }
                }
            }
        }
    }
}
