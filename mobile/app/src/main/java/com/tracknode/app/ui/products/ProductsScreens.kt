package com.tracknode.app.ui.products

import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import com.tracknode.app.ui.common.OfflineBlock
import com.tracknode.app.ui.common.AppIcons
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.heightIn
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Checkbox
import androidx.compose.ui.draw.clip
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.sp
import com.tracknode.app.ui.QueueMark
import com.tracknode.app.ui.Selection
import com.tracknode.app.ui.common.BrandFont
import com.tracknode.app.ui.currentCompany
import com.tracknode.app.ui.scan.CameraAccess
import com.tracknode.app.ui.scan.CameraScanner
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
import com.tracknode.app.core.formatWhen
import com.tracknode.app.data.repo.ProductDetail
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.shortTitle
import com.tracknode.app.domain.subtitle
import com.tracknode.app.domain.fullDetails
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.Seal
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
fun ProductsScreen(onOpen: (String) -> Unit, onNew: () -> Unit, onRegister: (ids: List<String>) -> Unit) {
    val vm = containerViewModel { ProductsViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    val query by vm.query.collectAsStateWithLifecycle()
    val found by vm.found.collectAsStateWithLifecycle()
    val queue by vm.queue.collectAsStateWithLifecycle()
    val selection by vm.selection.collectAsStateWithLifecycle()
    val canWrite by vm.canWrite.collectAsStateWithLifecycle()
    val company = currentCompany()
    BackHandler(enabled = selection != null) { vm.cancelSelection() }

    Column(Modifier.fillMaxSize()) {
        val sel = selection
        if (sel == null) {
            ScreenHeader(company.itemLabelPlural, large = true) {
                if (canWrite) {
                    if (state is ListState.Loaded) IconButton(onClick = { vm.startSelection() }) { Icon(AppIcons.Checklist, contentDescription = "Selecionar vários itens", tint = MaterialTheme.colorScheme.primary) }
                    IconButton(onClick = onNew) { Icon(AppIcons.Plus, contentDescription = "Adicionar item avulso", tint = MaterialTheme.colorScheme.primary) }
                }
            }
        } else {
            SelectionHeader(sel, onClose = vm::cancelSelection, onScanner = vm::toggleScanner)
        }
        if (sel?.scanning == true) {
            val haptics = LocalHapticFeedback.current
            ScannerPane(sel.notice) { raw -> vm.onScan(raw) { haptics.performHapticFeedback(HapticFeedbackType.LongPress) } }
        } else {
            OutlinedTextField(
                value = query, onValueChange = vm::onQuery, placeholder = { Text("Buscar por código ou modelo") }, singleLine = true,
                leadingIcon = { Icon(AppIcons.Search, contentDescription = null, modifier = Modifier.size(20.dp)) },
                trailingIcon = if (query.isEmpty()) null else { { IconButton(onClick = { vm.onQuery("") }) { Icon(AppIcons.Close, contentDescription = "Limpar a busca", modifier = Modifier.size(18.dp)) } } },
                modifier = Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 8.dp),
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
            )
        }
        Box(Modifier.weight(1f)) {
            when (val s = state) {
                ListState.Loading -> LoadingBox()
                is ListState.Failed -> ErrorWithRetry(s.message, vm::load)
                is ListState.Loaded -> Column {
                    if (s.offline) InfoBanner("Sem conexão: mostrando dados salvos no aparelho.", Modifier.padding(horizontal = 24.dp, vertical = 8.dp))
                    // Escaneando, a lista é a própria seleção: o item lido pode estar longe do que a tela mostra.
                    val rows = if (sel?.scanning == true) sel.items else found
                    when {
                        rows.isEmpty() && sel?.scanning == true -> Unit
                        s.items.isEmpty() -> Text("Nenhum item cadastrado.", Modifier.padding(24.dp))
                        rows.isEmpty() && query.isNotBlank() -> Text("Nada encontrado para \"${query.trim()}\".", Modifier.padding(24.dp))
                        else -> LazyColumn(Modifier.fillMaxSize()) {
                            items(rows, key = { it.id }) { p ->
                                ProductRow(
                                    p, company, queue[p.id], selected = sel?.let { p.id in it.ids },
                                    onClick = { if (sel == null) onOpen(p.id) else vm.toggle(p) },
                                    onLongClick = { if (sel == null) vm.startSelection(p) },
                                )
                            }
                        }
                    }
                }
            }
        }
        if (sel != null) Button(
            onClick = { onRegister(sel.items.map { it.id }) }, enabled = sel.items.isNotEmpty(),
            modifier = Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 12.dp).heightIn(min = 52.dp),
        ) { Text(if (sel.items.isEmpty()) "Registrar etapa" else "Registrar etapa em ${sel.items.size}") }
    }
}

@Composable
private fun SelectionHeader(sel: Selection, onClose: () -> Unit, onScanner: () -> Unit) {
    Column {
        Row(Modifier.fillMaxWidth().statusBarsPadding().height(64.dp).padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onClose) { Icon(AppIcons.Close, contentDescription = "Sair da seleção") }
            Text(
                if (sel.items.size == 1) "1 selecionado" else "${sel.items.size} selecionados",
                Modifier.weight(1f), style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Medium,
            )
            IconButton(onClick = onScanner) {
                Icon(if (sel.scanning) AppIcons.Checklist else AppIcons.Scan, contentDescription = if (sel.scanning) "Voltar à lista" else "Escanear vários", tint = MaterialTheme.colorScheme.primary)
            }
        }
        Text(
            if (sel.scanning) "Aponte para um QR de cada vez." else "Toque nos itens ou escaneie vários QRs em sequência.",
            Modifier.padding(horizontal = 24.dp, vertical = 4.dp), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
private fun ScannerPane(notice: String?, onCode: (String) -> Unit) {
    CameraAccess { CameraScanner(onCode, Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 8.dp).height(220.dp).clip(RoundedCornerShape(20.dp))) }
    // Região viva: o leitor de tela anuncia cada leitura.
    Text(notice ?: "Nenhum QR lido ainda.", Modifier.padding(horizontal = 24.dp, vertical = 4.dp).semantics { liveRegion = LiveRegionMode.Polite }, style = MaterialTheme.typography.bodyMedium)
}

/** [selected] nulo = lista normal; senão, a linha é uma caixa de seleção. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ProductRow(p: Product, company: Company, mark: QueueMark?, selected: Boolean?, onClick: () -> Unit, onLongClick: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    val press = if (selected == null) Modifier.combinedClickable(onClick = onClick, onLongClick = onLongClick, onLongClickLabel = "Selecionar vários itens")
    else Modifier.toggleable(selected, role = Role.Checkbox) { onClick() }
    Row(
        Modifier.fillMaxWidth().then(press).padding(horizontal = 24.dp, vertical = 14.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically,
    ) {
        if (selected != null) Checkbox(checked = selected, onCheckedChange = null)
        // Etapa à direita quando cabe; com fonte grande ela desce, e nome e detalhes continuam em uma linha cada.
        FlowRow(
            Modifier.weight(1f), horizontalArrangement = Arrangement.SpaceBetween,
            verticalArrangement = Arrangement.spacedBy(8.dp), itemVerticalAlignment = Alignment.CenterVertically,
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(p.shortTitle(), style = MaterialTheme.typography.titleMedium)
                Text(p.subtitle(), style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
                mark?.let {
                    Text(
                        "${company.stageLabel(it.status)}: ${if (it.rejected) "não enviado" else "aguardando envio"}",
                        style = MaterialTheme.typography.bodyMedium, color = if (it.rejected) scheme.error else scheme.tertiary,
                    )
                }
            }
            // Na seleção a caixa já ocupa a linha: a etapa vai sem fundo, para caber ao lado.
            if (selected == null) StatusChip(company.stageOf(p)) else Text(company.stageOf(p), style = MaterialTheme.typography.labelLarge)
        }
    }
    HorizontalDivider(Modifier.padding(horizontal = 24.dp), color = scheme.outlineVariant)
}

@Composable
fun NewProductScreen(onBack: () -> Unit, onCreated: (String) -> Unit) {
    val vm = containerViewModel { NewProductViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    LaunchedEffect(s.created) { s.created?.let { onCreated(it.id) } }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Adicionar item avulso", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            OutlinedTextField(s.name, { v -> vm.edit { it.copy(name = v) } }, label = { Text("Nome *") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.sku, { v -> vm.edit { it.copy(sku = v) } }, label = { Text("Código *") }, supportingText = { Text("Código de barras (EAN-13) ou código interno. É o que o app procura ao escanear.") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.origin, { v -> vm.edit { it.copy(origin = v) } }, label = { Text("Origem") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.lot, { v -> vm.edit { it.copy(lot = v) } }, label = { Text("Lote") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(s.description, { v -> vm.edit { it.copy(description = v) } }, label = { Text("Descrição") }, minLines = 3, modifier = Modifier.fillMaxWidth())
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(onClick = vm::submit, enabled = s.canSubmit, modifier = Modifier.fillMaxWidth().height(52.dp)) { Text(if (s.saving) "Salvando…" else "Adicionar") }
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

    // Volta da tela "Registrar etapa": recarrega para mostrar o evento novo ou o pendente. Volta do Etherscan: recarrega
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

    val company = currentCompany()
    Column(Modifier.fillMaxSize()) {
        ScreenHeader(company.itemLabel, onBack) {
            if (state is DetailState.Loaded) {
                IconButton(onClick = onQr) { Icon(AppIcons.Qr, contentDescription = "QR code do item", tint = MaterialTheme.colorScheme.primary) }
            }
        }
        when (val s = state) {
            DetailState.Loading -> LoadingBox()
            is DetailState.Failed -> ErrorWithRetry(s.message, vm::load)
            is DetailState.Loaded -> DetailContent(s.detail, company, verify, canWrite, chainId, onNewEvent, vm::verifyIntegrity, onTxOpened = { openedTx = true })
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun DetailContent(d: ProductDetail, company: Company, verify: VerifyState, canWrite: Boolean, chainId: Long?, onNewEvent: () -> Unit, onVerify: () -> Unit, onTxOpened: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    val checks = (verify as? VerifyState.Done)?.report?.events?.associateBy { it.eventId }.orEmpty()
    val total = d.pending.size + d.events.size
    Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            val p = d.product
            p.serialNumber?.let { n ->
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("$n", Modifier.alignByBaseline(), fontSize = 48.sp, lineHeight = 52.sp, fontFamily = BrandFont, fontWeight = FontWeight.Bold)
                    p.editionSize?.let { Text("de $it", Modifier.alignByBaseline(), fontSize = 20.sp, fontFamily = BrandFont, color = scheme.onSurfaceVariant) }
                }
            }
            Text(p.name, style = MaterialTheme.typography.headlineSmall, fontWeight = if (p.serialNumber == null) FontWeight.Bold else FontWeight.Medium)
            if (p.serialNumber == null) {
                // Com fonte grande, o código desce inteiro para a linha de baixo em vez de quebrar ao meio.
                FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(6.dp), itemVerticalAlignment = Alignment.CenterVertically) {
                    StatusChip(company.stageOf(p))
                    Text(p.skuAndLot(), style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
                }
            } else {
                p.fullDetails().ifEmpty { null }?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
                Text(p.sku, style = MaterialTheme.typography.bodyMedium, fontFamily = FontFamily.Monospace, color = scheme.onSurfaceVariant)
            }
            d.product.origin?.let { Text("Origem: $it", style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
            d.product.description?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
        }

        // Lado a lado como no desenho; com fonte grande o rótulo quebra em duas linhas em vez de ser cortado.
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
            if (canWrite) Button(onClick = onNewEvent, modifier = Modifier.weight(1f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 8.dp)) {
                Text("Registrar etapa", textAlign = TextAlign.Center)
            }
            OutlinedButton(
                onClick = onVerify, enabled = verify != VerifyState.Running && !d.fromCache,
                modifier = Modifier.weight(1f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 8.dp),
            ) { Text(if (verify == VerifyState.Running) "Verificando…" else "Verificar", textAlign = TextAlign.Center) }
        }
        if (d.fromCache) OfflineBlock()
        when (verify) {
            is VerifyState.Done -> SealBlock(verify.report.seal, detail = "${com.tracknode.app.domain.SealCopy.summary(verify.report.seal, verify.report.events.count { it.seal == Seal.TAMPERED })} Conferido em ${formatWhen(verify.report.checkedAt)}.")
            is VerifyState.Failed -> Text(verify.message, color = scheme.error)
            else -> Unit
        }

        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            TimelineHeader(total, waiting = d.pending.count { it.rejection == null })
            when {
                d.eventsUnknown -> Text("O histórico ainda não foi baixado neste aparelho. Conecte-se para vê-lo.", color = scheme.onSurfaceVariant)
                total == 0 -> Text("Nenhuma etapa registrada.", color = scheme.onSurfaceVariant)
            }
            d.pending.forEachIndexed { i, e -> PendingEventCard(e, company.stageLabel(e.status), last = d.events.isEmpty() && i == d.pending.lastIndex) }
            d.events.forEachIndexed { i, e -> EventCard(e, company.stageLabel(e.status), checks[e.id], txExplorerUrl(chainId, e.onChainTxHash), onTxOpened, last = i == d.events.lastIndex) }
        }
    }
}
