package com.tracknode.app.ui.products

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.lifecycle.repeatOnLifecycle
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.core.formatUtc
import com.tracknode.app.data.repo.ProductDetail
import com.tracknode.app.domain.PRODUCT_STATUS_LABEL
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.labelOf
import com.tracknode.app.ui.DetailState
import com.tracknode.app.ui.ListState
import com.tracknode.app.ui.NewProductViewModel
import com.tracknode.app.ui.ProductDetailViewModel
import com.tracknode.app.ui.ProductsViewModel
import com.tracknode.app.ui.VerifyState
import com.tracknode.app.ui.common.ErrorWithRetry
import com.tracknode.app.ui.common.EventCard
import com.tracknode.app.ui.common.LoadingBox
import com.tracknode.app.ui.common.PendingEventCard
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.common.SealBlock
import com.tracknode.app.ui.containerViewModel

@Composable
fun ProductsScreen(onOpen: (String) -> Unit, onNew: () -> Unit) {
    val vm = containerViewModel { ProductsViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    val lot by vm.lotText.collectAsStateWithLifecycle()
    val canWrite by vm.canWrite.collectAsStateWithLifecycle()

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Produtos") { if (canWrite) TextButton(onClick = onNew) { Text("Novo produto") } }
        Row(Modifier.padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            OutlinedTextField(
                value = lot, onValueChange = vm::onLotText, label = { Text("Filtrar por lote") }, singleLine = true, modifier = Modifier.weight(1f),
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                keyboardActions = androidx.compose.foundation.text.KeyboardActions(onSearch = { vm.applyOrClear() }),
            )
            TextButton(onClick = vm::applyOrClear) { Text(if (lot.isBlank() && vm.filterApplied) "Limpar" else "Filtrar") }
        }
        when (val s = state) {
            ListState.Loading -> LoadingBox()
            is ListState.Failed -> ErrorWithRetry(s.message, vm::load)
            is ListState.Loaded -> {
                if (s.offline) Text("Offline: mostrando dados salvos no aparelho.", color = MaterialTheme.colorScheme.tertiary, modifier = Modifier.padding(16.dp))
                if (s.items.isEmpty()) {
                    Text(if (lot.isNotBlank()) "Nenhum produto no lote $lot." else "Nenhum produto cadastrado.", Modifier.padding(16.dp))
                } else {
                    LazyColumn(Modifier.fillMaxSize()) {
                        items(s.items, key = { it.id }) { p -> ProductRow(p) { onOpen(p.id) } }
                    }
                }
            }
        }
    }
}

@Composable
private fun ProductRow(p: Product, onClick: () -> Unit) {
    Column(Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 16.dp, vertical = 12.dp)) {
        Text(p.name, style = MaterialTheme.typography.titleMedium)
        Text(
            listOfNotNull("SKU ${p.sku}", p.lotCode?.let { "Lote $it" }, PRODUCT_STATUS_LABEL.labelOf(p.currentStatus)).joinToString(" · "),
            style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
    HorizontalDivider(Modifier.padding(horizontal = 16.dp))
}

@Composable
fun NewProductScreen(onBack: () -> Unit, onCreated: (String) -> Unit) {
    val vm = containerViewModel { NewProductViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    LaunchedEffect(s.created) { s.created?.let { onCreated(it.id) } }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Novo produto", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            OutlinedTextField(s.name, { v -> vm.edit { it.copy(name = v) } }, label = { Text("Nome *") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.sku, { v -> vm.edit { it.copy(sku = v) } }, label = { Text("SKU *") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.origin, { v -> vm.edit { it.copy(origin = v) } }, label = { Text("Origem") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.lot, { v -> vm.edit { it.copy(lot = v) } }, label = { Text("Lote") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.description, { v -> vm.edit { it.copy(description = v) } }, label = { Text("Descrição") }, minLines = 3, modifier = Modifier.fillMaxWidth())
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(onClick = vm::submit, enabled = s.canSubmit, modifier = Modifier.fillMaxWidth()) { Text(if (s.saving) "Salvando…" else "Cadastrar") }
        }
    }
}

@Composable
fun ProductDetailScreen(productId: String, onBack: () -> Unit, onNewEvent: () -> Unit) {
    val vm = containerViewModel { ProductDetailViewModel(it, productId) }
    val state by vm.state.collectAsStateWithLifecycle()
    val verify by vm.verify.collectAsStateWithLifecycle()
    val canWrite by vm.canWrite.collectAsStateWithLifecycle()

    // Volta da tela "Registrar evento": recarrega para mostrar o evento novo ou o pendente.
    val lifecycle = androidx.lifecycle.compose.LocalLifecycleOwner.current.lifecycle
    androidx.compose.runtime.DisposableEffect(lifecycle) {
        val observer = androidx.lifecycle.LifecycleEventObserver { _, e -> if (e == androidx.lifecycle.Lifecycle.Event.ON_RESUME && state is DetailState.Loaded) vm.load() }
        lifecycle.addObserver(observer)
        onDispose { lifecycle.removeObserver(observer) }
    }

    // Prova ainda sem registro on-chain: consulta de novo só enquanto a tela está visível (sai da tela, para).
    androidx.compose.runtime.LaunchedEffect(lifecycle) {
        lifecycle.repeatOnLifecycle(androidx.lifecycle.Lifecycle.State.STARTED) { vm.watchPendingProofs() }
    }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Produto", onBack)
        when (val s = state) {
            DetailState.Loading -> LoadingBox()
            is DetailState.Failed -> ErrorWithRetry(s.message, vm::load)
            is DetailState.Loaded -> DetailContent(s.detail, verify, canWrite, onNewEvent, vm::verifyIntegrity)
        }
    }
}

@Composable
private fun DetailContent(d: ProductDetail, verify: VerifyState, canWrite: Boolean, onNewEvent: () -> Unit, onVerify: () -> Unit) {
    val checks = (verify as? VerifyState.Done)?.report?.events?.associateBy { it.eventId }.orEmpty()
    Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (d.fromCache) Text("Offline: dados salvos no aparelho.", color = MaterialTheme.colorScheme.tertiary)
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(d.product.name, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.SemiBold)
            Text("SKU ${d.product.sku} · ${PRODUCT_STATUS_LABEL.labelOf(d.product.currentStatus)}")
            d.product.origin?.let { Text("Origem: $it") }
            d.product.lotCode?.let { Text("Lote: $it") }
            d.product.description?.let { Text(it, style = MaterialTheme.typography.bodySmall) }
        }
        if (canWrite) Button(onClick = onNewEvent, modifier = Modifier.fillMaxWidth()) { Text("Registrar evento") }

        OutlinedButton(onClick = onVerify, enabled = verify != VerifyState.Running && !d.fromCache, modifier = Modifier.fillMaxWidth()) {
            Text(if (verify == VerifyState.Running) "Verificando…" else "Verificar integridade")
        }
        when (verify) {
            is VerifyState.Done -> SealBlock(verify.report.seal, detail = "${com.tracknode.app.domain.SealCopy.summary(verify.report.seal)} Conferido em ${formatUtc(verify.report.checkedAt)}.")
            is VerifyState.Failed -> Text(verify.message, color = MaterialTheme.colorScheme.error)
            else -> Unit
        }

        Text("Linha do tempo", style = MaterialTheme.typography.titleMedium)
        d.pending.forEach { PendingEventCard(it) }
        when {
            d.eventsUnknown -> Text("A linha do tempo ainda não foi baixada neste aparelho. Conecte-se para vê-la.")
            d.events.isEmpty() && d.pending.isEmpty() -> Text("Nenhum evento registrado.")
        }
        d.events.forEach { EventCard(it, checks[it.id]) }
    }
}
