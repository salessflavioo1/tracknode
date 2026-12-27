package com.tracknode.app.ui.products

import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import com.tracknode.app.ui.common.OfflineBlock
import com.tracknode.app.ui.common.AppIcons
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.ButtonDefaults
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.height
import com.tracknode.app.ui.common.InfoBanner
import com.tracknode.app.ui.common.StatusChip
import com.tracknode.app.ui.common.TimelineHeader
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
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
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
import com.tracknode.app.domain.txExplorerUrl
import com.tracknode.app.domain.skuAndLot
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
        ScreenHeader("Produtos", large = true) {
            if (canWrite) FilledTonalButton(
                onClick = onNew, contentPadding = PaddingValues(start = 12.dp, end = 16.dp),
                colors = ButtonDefaults.filledTonalButtonColors(containerColor = MaterialTheme.colorScheme.primaryContainer, contentColor = MaterialTheme.colorScheme.onPrimaryContainer),
            ) {
                Icon(AppIcons.Plus, contentDescription = null, modifier = Modifier.size(18.dp))
                Text("Novo produto", Modifier.padding(start = 6.dp))
            }
        }
        Row(Modifier.padding(horizontal = 24.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            OutlinedTextField(
                value = lot, onValueChange = vm::onLotText, label = { Text("Filtrar por lote") }, leadingIcon = { Icon(AppIcons.Search, contentDescription = null, modifier = Modifier.size(20.dp)) }, singleLine = true, modifier = Modifier.weight(1f),
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                keyboardActions = androidx.compose.foundation.text.KeyboardActions(onSearch = { vm.applyOrClear() }),
            )
            TextButton(onClick = vm::applyOrClear) { Text(if (lot.isBlank() && vm.filterApplied) "Limpar" else "Filtrar") }
        }
        when (val s = state) {
            ListState.Loading -> LoadingBox()
            is ListState.Failed -> ErrorWithRetry(s.message, vm::load)
            is ListState.Loaded -> {
                if (s.offline) InfoBanner("Sem conexão: mostrando dados salvos no aparelho.", Modifier.padding(horizontal = 24.dp, vertical = 8.dp))
                if (s.items.isEmpty()) {
                    Text(if (lot.isNotBlank()) "Nenhum produto no lote $lot." else "Nenhum produto cadastrado.", Modifier.padding(24.dp))
                } else {
                    LazyColumn(Modifier.fillMaxSize()) {
                        items(s.items, key = { it.id }) { p -> ProductRow(p) { onOpen(p.id) } }
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ProductRow(p: Product, onClick: () -> Unit) {
    // Etiqueta à direita quando cabe; com fonte grande ela desce, e nome e SKU continuam em uma linha cada.
    FlowRow(
        Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 24.dp, vertical = 14.dp),
        horizontalArrangement = Arrangement.SpaceBetween, verticalArrangement = Arrangement.spacedBy(8.dp), itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(p.name, style = MaterialTheme.typography.titleMedium)
            Text(
                listOfNotNull(p.sku, p.lotCode?.let { "Lote $it" }).joinToString(" · "),
                style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        StatusChip(PRODUCT_STATUS_LABEL.labelOf(p.currentStatus))
    }
    HorizontalDivider(Modifier.padding(horizontal = 24.dp), color = MaterialTheme.colorScheme.outlineVariant)
}

@Composable
fun NewProductScreen(onBack: () -> Unit, onCreated: (String) -> Unit) {
    val vm = containerViewModel { NewProductViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    LaunchedEffect(s.created) { s.created?.let { onCreated(it.id) } }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Novo produto", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            OutlinedTextField(s.name, { v -> vm.edit { it.copy(name = v) } }, label = { Text("Nome *") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.sku, { v -> vm.edit { it.copy(sku = v) } }, label = { Text("SKU *") }, supportingText = { Text("Código de barras (EAN-13) ou código interno. É o que o app procura ao escanear.") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.origin, { v -> vm.edit { it.copy(origin = v) } }, label = { Text("Origem") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.lot, { v -> vm.edit { it.copy(lot = v) } }, label = { Text("Lote") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.description, { v -> vm.edit { it.copy(description = v) } }, label = { Text("Descrição") }, minLines = 3, modifier = Modifier.fillMaxWidth())
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(onClick = vm::submit, enabled = s.canSubmit, modifier = Modifier.fillMaxWidth().height(52.dp)) { Text(if (s.saving) "Salvando…" else "Cadastrar") }
        }
    }
}

@Composable
fun ProductDetailScreen(productId: String, onBack: () -> Unit, onNewEvent: () -> Unit, onQr: () -> Unit) {
    val vm = containerViewModel { ProductDetailViewModel(it, productId) }
    val state by vm.state.collectAsStateWithLifecycle()
    val verify by vm.verify.collectAsStateWithLifecycle()
    val canWrite by vm.canWrite.collectAsStateWithLifecycle()
    val chainId by vm.chainId.collectAsStateWithLifecycle()

    // Volta da tela "Registrar evento": recarrega para mostrar o evento novo ou o pendente. Volta do Etherscan: recarrega
    // em silêncio, para não apagar o selo que a pessoa acabou de conferir.
    var openedTx by remember { mutableStateOf(false) }
    val lifecycle = androidx.lifecycle.compose.LocalLifecycleOwner.current.lifecycle
    androidx.compose.runtime.DisposableEffect(lifecycle) {
        val observer = androidx.lifecycle.LifecycleEventObserver { _, e -> if (e == androidx.lifecycle.Lifecycle.Event.ON_RESUME && state is DetailState.Loaded) {
            vm.load(quiet = openedTx)
            openedTx = false
        } }
        lifecycle.addObserver(observer)
        onDispose { lifecycle.removeObserver(observer) }
    }

    // Prova ainda sem registro on-chain: consulta de novo só enquanto a tela está visível (sai da tela, para).
    androidx.compose.runtime.LaunchedEffect(lifecycle) {
        lifecycle.repeatOnLifecycle(androidx.lifecycle.Lifecycle.State.STARTED) { vm.watchPendingProofs() }
    }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Produto", onBack) {
            if (state is DetailState.Loaded) {
                IconButton(onClick = onQr) { Icon(AppIcons.Qr, contentDescription = "QR code do produto", tint = MaterialTheme.colorScheme.primary) }
            }
        }
        when (val s = state) {
            DetailState.Loading -> LoadingBox()
            is DetailState.Failed -> ErrorWithRetry(s.message, vm::load)
            is DetailState.Loaded -> DetailContent(s.detail, verify, canWrite, chainId, onNewEvent, vm::verifyIntegrity, onTxOpened = { openedTx = true })
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun DetailContent(d: ProductDetail, verify: VerifyState, canWrite: Boolean, chainId: Long?, onNewEvent: () -> Unit, onVerify: () -> Unit, onTxOpened: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    val checks = (verify as? VerifyState.Done)?.report?.events?.associateBy { it.eventId }.orEmpty()
    val total = d.pending.size + d.events.size
    Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(d.product.name, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
            // Com fonte grande, o SKU desce inteiro para a linha de baixo em vez de quebrar ao meio.
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(6.dp), itemVerticalAlignment = Alignment.CenterVertically) {
                StatusChip(PRODUCT_STATUS_LABEL.labelOf(d.product.currentStatus))
                Text(d.product.skuAndLot(), style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
            }
            d.product.origin?.let { Text("Origem: $it", style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
            d.product.description?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
        }

        // Lado a lado como no desenho; com fonte grande o rótulo quebra em duas linhas em vez de ser cortado.
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
            if (canWrite) Button(onClick = onNewEvent, modifier = Modifier.weight(1f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 8.dp)) {
                Text("Registrar evento", textAlign = TextAlign.Center)
            }
            OutlinedButton(
                onClick = onVerify, enabled = verify != VerifyState.Running && !d.fromCache,
                modifier = Modifier.weight(1.2f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 8.dp),
            ) { Text(if (verify == VerifyState.Running) "Verificando…" else "Verificar integridade", textAlign = TextAlign.Center) }
        }
        if (d.fromCache) OfflineBlock()
        when (verify) {
            is VerifyState.Done -> SealBlock(verify.report.seal, detail = "${com.tracknode.app.domain.SealCopy.summary(verify.report.seal, verify.report.events.count { it.seal == Seal.TAMPERED })} Conferido em ${formatUtc(verify.report.checkedAt)}.")
            is VerifyState.Failed -> Text(verify.message, color = scheme.error)
            else -> Unit
        }

        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            TimelineHeader(total, waiting = d.pending.count { it.rejection == null })
            when {
                d.eventsUnknown -> Text("A linha do tempo ainda não foi baixada neste aparelho. Conecte-se para vê-la.", color = scheme.onSurfaceVariant)
                total == 0 -> Text("Nenhum evento registrado.", color = scheme.onSurfaceVariant)
            }
            d.pending.forEachIndexed { i, e -> PendingEventCard(e, last = d.events.isEmpty() && i == d.pending.lastIndex) }
            d.events.forEachIndexed { i, e -> EventCard(e, checks[e.id], txExplorerUrl(chainId, e.onChainTxHash), onTxOpened, last = i == d.events.lastIndex) }
        }
    }
}
