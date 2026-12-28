package com.tracknode.app.ui.customer

import android.content.Intent
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import com.tracknode.app.core.formatDay
import com.tracknode.app.core.formatWhen
import com.tracknode.app.core.toBitmap
import com.tracknode.app.domain.OwnedItem
import com.tracknode.app.domain.OwnerNotice
import com.tracknode.app.domain.fullTitle
import com.tracknode.app.domain.inviteMessage
import com.tracknode.app.domain.inviteQrText
import com.tracknode.app.domain.qrMatrix
import com.tracknode.app.domain.shortTitle
import com.tracknode.app.ui.common.ActionRow
import com.tracknode.app.ui.common.ActionScreen
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.common.ErrorText
import com.tracknode.app.ui.common.ErrorWithRetry
import com.tracknode.app.ui.common.ItemNumber
import com.tracknode.app.ui.common.ItemPhoto
import com.tracknode.app.ui.common.LoadingBox
import com.tracknode.app.ui.common.MainButton
import com.tracknode.app.ui.common.NoteBox
import com.tracknode.app.ui.common.NoticeRed
import com.tracknode.app.ui.common.OwnerNoticeBlock
import com.tracknode.app.ui.common.PlainButton
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.common.SealBlock
import com.tracknode.app.ui.common.SecondButton
import com.tracknode.app.ui.common.SecretCodeField
import com.tracknode.app.ui.containerViewModel

// ---------------- 8. meus itens ----------------

@Composable
fun MyItemsScreen(onOpen: (String) -> Unit, onReceive: () -> Unit, onScan: () -> Unit) {
    val vm = containerViewModel { MyItemsViewModel(it) }
    val state by vm.items.collectAsStateWithLifecycle()
    val stale by vm.stale.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { vm.refresh() }
    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Meus itens", large = true)
        LazyColumn(Modifier.weight(1f).padding(horizontal = 24.dp)) {
            item { ReceiveBanner(onReceive) }
            stale?.let { item { Column(Modifier.padding(top = 12.dp)) { ErrorText("$it A lista pode estar desatualizada.") } } }
            when (val s = state) {
                Load.Loading -> item { LoadingBox() }
                is Load.Failed -> item { ErrorWithRetry(s.message, vm::refresh) }
                is Load.Ready -> if (s.value.isEmpty()) {
                    item { Column(Modifier.padding(top = 16.dp)) { NoteBox("Nenhum item ainda", "Escaneie o QR de um item que é seu e registre-o com o código secreto que veio com ele.") } }
                } else {
                    items(s.value, key = { it.item.product.id }) { OwnedRow(it) { onOpen(it.item.product.id) } }
                }
            }
        }
        Column(Modifier.padding(horizontal = 24.dp, vertical = 12.dp)) { SecondButton(if ((state as? Load.Ready)?.value?.isEmpty() == true) "Escanear item" else "Escanear outro item", onScan) }
    }
}

@Composable
private fun ReceiveBanner(onReceive: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainer, RoundedCornerShape(12.dp)).padding(start = 16.dp, top = 6.dp, bottom = 6.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Icon(AppIcons.Gift, null, Modifier.size(22.dp), tint = MaterialTheme.colorScheme.primary)
        Text("Recebeu um convite de transferência?", Modifier.weight(1f))
        TextButton(onReceive) { Text("Receber") }
    }
}

@Composable
private fun OwnedRow(o: OwnedItem, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = onClick).padding(vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        ItemPhoto(o.item.photoId, maxPx = 200, Modifier.size(56.dp).clip(RoundedCornerShape(8.dp)))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(o.item.product.shortTitle(), style = MaterialTheme.typography.titleMedium)
            o.item.from.ifEmpty { null }?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            if (o.notice != null) Tag("Marcado como ${o.notice.word}", NoticeRed, Color.White)
            else if (o.transferExpiresAt != null) Tag("Transferência aguardando", MaterialTheme.colorScheme.secondaryContainer, MaterialTheme.colorScheme.onSecondaryContainer)
        }
        Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
    HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
}

@Composable
private fun Tag(text: String, background: Color, color: Color) =
    Text(text, Modifier.background(background, RoundedCornerShape(6.dp)).padding(horizontal = 10.dp, vertical = 3.dp), color = color, fontSize = 13.sp, fontWeight = FontWeight.Medium)

// ---------------- 9. item meu ----------------

@Composable
fun MyItemScreen(id: String, onBack: () -> Unit, onTransfer: () -> Unit, onNotice: () -> Unit, onRelease: () -> Unit, onHistory: () -> Unit) {
    val vm = containerViewModel { MyItemViewModel(it, id) }
    val state by vm.state.collectAsStateWithLifecycle()
    val busy by vm.busy.collectAsStateWithLifecycle()
    val error by vm.error.collectAsStateWithLifecycle()
    val gone by vm.gone.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { vm.refresh() }
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    LaunchedEffect(lifecycle) { lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) { vm.watchPendingProof() } }
    val mine = (state as? Load.Ready)?.value
    if (gone) {
        ActionScreen("Item", onBack, actions = { MainButton("Voltar para os meus itens", onBack) }) { NoteBox("Este item não está mais no seu nome", "A transferência foi aceita ou ele foi devolvido à empresa.") }
        return
    }
    ActionScreen(mine?.owned?.item?.product?.name ?: "Item", onBack, actions = {
        if (mine != null) {
            if (mine.owned.notice != null) Text("Para transferir, retire antes o aviso de ${if (mine.owned.notice == OwnerNotice.LOST) "perda" else "roubo"}.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            MainButton("Transferir para outra pessoa", onTransfer, enabled = mine.owned.notice == null)
        }
    }) {
        when (val s = state) {
            Load.Loading -> LoadingBox()
            is Load.Failed -> ErrorWithRetry(s.message, vm::refresh)
            is Load.Ready -> MyItemContent(s.value, busy, vm::clearNotice, onNotice, onRelease, onHistory)
        }
        ErrorText(error)
    }
}

@Composable
private fun MyItemContent(m: MyItem, busy: Boolean, onClearNotice: () -> Unit, onNotice: () -> Unit, onRelease: () -> Unit, onHistory: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    val p = m.owned.item.product
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Tag("Seu item", scheme.primaryContainer, scheme.onPrimaryContainer)
        Text("desde ${formatDay(m.owned.since)}", style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
    }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        p.serialNumber?.let { ItemNumber(it, p.editionSize) }
        m.owned.item.from.ifEmpty { null }?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
    }
    m.owned.notice?.let { OwnerNoticeBlock(it, m.owned.noticeAt, source = false) }
    m.report?.let { SealBlock(it.report.seal) } ?: NoteBox(null, "Não foi possível conferir o selo agora.")
    m.owned.transferExpiresAt?.let { NoteBox("Transferência aguardando", "O convite vale até ${formatWhen(it)}. O item continua seu até a outra pessoa aceitar.") }
    Column {
        if (m.owned.notice == null) ActionRow(AppIcons.Warning, "Perdi ou foi roubado", "Quem escanear vê um aviso", chevron = true, onClick = onNotice)
        else ActionRow(AppIcons.CircleCheck, "Retirar o aviso", "Encontrou o item? A página volta ao normal", enabled = !busy, onClick = onClearNotice)
        ActionRow(AppIcons.Back, "Devolver à empresa", "Você deixa de ser o dono", chevron = true, onClick = onRelease)
        val steps = m.report?.events?.size
        ActionRow(AppIcons.History, "Ver o histórico", steps?.let { "$it ${if (it == 1) "etapa" else "etapas"}" }, chevron = true, onClick = onHistory)
    }
}

// ---------------- 7. código secreto ----------------

@Composable
fun ClaimScreen(id: String, onBack: () -> Unit, onDone: () -> Unit) {
    val vm = containerViewModel { ClaimViewModel(it, id) }
    val s by vm.state.collectAsStateWithLifecycle()
    val item by vm.item.collectAsStateWithLifecycle()
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    ActionScreen("Registrar em meu nome", onBack, actions = { MainButton("Registrar em meu nome", { vm.submit(onDone) }, enabled = s.complete, busy = s.busy) }) {
        item?.let { Text(it.product.fullTitle(), style = MaterialTheme.typography.titleMedium) }
        Text("Digite o código de 12 letras e números. Ele fica na etiqueta interna coberta ou no cartão que veio com o item.", color = muted)
        SecretCodeField(s.code, "Código secreto", vm::onCode, onDone = { vm.submit(onDone) })
        ErrorText(s.error)
        Text("O código só funciona uma vez. Depois disso, para passar o item adiante você usa \"Transferir\".", style = MaterialTheme.typography.bodyMedium, color = muted)
        NoteBox(null, "Ninguém vê o seu nome ou e-mail, nem a empresa. A página do item mostra só \"tem dono\".", icon = AppIcons.Lock)
    }
}

// ---------------- 10. perdido ou roubado ----------------

@Composable
fun NoticeScreen(id: String, onBack: () -> Unit) {
    val vm = containerViewModel { MyItemViewModel(it, id) }
    val state by vm.state.collectAsStateWithLifecycle()
    val busy by vm.busy.collectAsStateWithLifecycle()
    val error by vm.error.collectAsStateWithLifecycle()
    val gone by vm.gone.collectAsStateWithLifecycle()
    var chosen by rememberSaveable { mutableStateOf<OwnerNotice?>(null) }
    LaunchedEffect(Unit) { vm.refresh() }
    LaunchedEffect(gone) { if (gone) onBack() }
    ActionScreen("Avisar sobre o item", onBack, actions = {
        MainButton("Publicar aviso", { chosen?.let { vm.publish(it, onBack) } }, enabled = chosen != null, busy = busy)
        PlainButton("Cancelar", onBack)
    }) {
        val title = (state as? Load.Ready)?.value?.owned?.item?.product?.fullTitle()
        Text("O que aconteceu com ${title ?: "o item"}?", style = MaterialTheme.typography.titleMedium)
        Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Choice("Perdi", chosen == OwnerNotice.LOST) { chosen = OwnerNotice.LOST }
            Choice("Foi roubado", chosen == OwnerNotice.STOLEN) { chosen = OwnerNotice.STOLEN }
        }
        chosen?.let {
            Text("Quem escanear verá:", style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
            OwnerNoticeBlock(it, com.tracknode.app.core.nowIso(), source = false)
        }
        Text(
            "O selo não muda: ele fala dos registros, não de quem está com o item. Enquanto o aviso estiver ativo, o item não pode ser transferido, e um convite aberto deixa de valer.",
            style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        ErrorText(error)
    }
}

@Composable
private fun Choice(text: String, selected: Boolean, onSelect: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).border(if (selected) 2.dp else 1.dp, if (selected) scheme.primary else scheme.outlineVariant, RoundedCornerShape(12.dp))
            .selectable(selected, role = Role.RadioButton, onClick = onSelect).heightIn(min = 56.dp).padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        RadioButton(selected, onClick = null)
        Text(text)
    }
}

// ---------------- 11. convite ----------------

@Composable
fun InviteScreen(id: String, onBack: () -> Unit) {
    val vm = containerViewModel { InviteViewModel(it, id) }
    val state by vm.state.collectAsStateWithLifecycle()
    val item by vm.item.collectAsStateWithLifecycle()
    val error by vm.error.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    ActionScreen("Transferir", onBack, actions = {
        when (val s = state) {
            is InviteState.Open -> MainButton("Enviar convite", {
                val product = item?.product ?: return@MainButton
                val text = inviteMessage(product, s.invite.code, formatWhen(s.invite.expiresAt))
                val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, text)
                runCatching { context.startActivity(Intent.createChooser(send, null)) }
            })
            is InviteState.AlreadyOpen -> MainButton("Criar outro convite", vm::replace)
            else -> Unit
        }
        if (state is InviteState.Open || state is InviteState.AlreadyOpen) PlainButton("Cancelar convite", { vm.cancel(onBack) })
    }) {
        when (val s = state) {
            InviteState.Loading -> LoadingBox()
            is InviteState.Failed -> ErrorWithRetry(s.message, vm::load)
            is InviteState.AlreadyOpen -> NoteBox(
                "Já existe um convite aberto",
                "Ele vale até ${formatWhen(s.expiresAt)}. Por segurança, o código não aparece de novo. Se ele se perdeu, crie outro: o anterior deixa de valer.",
            )
            is InviteState.Open -> {
                Text("Mostre o QR ou envie o código para quem vai receber ${item?.product?.fullTitle() ?: "o item"}.")
                // Fundo branco também no tema escuro: QR invertido não é lido por todo leitor.
                Box(Modifier.fillMaxWidth().background(Color.White, RoundedCornerShape(16.dp)).padding(8.dp), contentAlignment = Alignment.Center) {
                    val qr = remember(s.invite.code) { qrMatrix(inviteQrText(s.invite.code)).toBitmap().asImageBitmap() }
                    Image(qr, contentDescription = "QR do convite", Modifier.size(220.dp), filterQuality = FilterQuality.None)
                }
                Text(
                    s.invite.code, Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainer, RoundedCornerShape(12.dp)).padding(14.dp),
                    fontFamily = FontFamily.Monospace, fontSize = 20.sp, textAlign = TextAlign.Center,
                )
                Text("Vale até ${formatWhen(s.invite.expiresAt)}, e funciona uma vez. O item continua seu até a outra pessoa aceitar.", style = MaterialTheme.typography.bodyMedium, color = muted)
                Text("Entregue só a quem você conhece: quem usar o código vira o dono.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.tertiary)
            }
        }
        ErrorText(error)
    }
}

// ---------------- 12. receber ----------------

/** [scanned]: código lido do QR do convite; nulo = a pessoa digita. */
@Composable
fun ReceiveScreen(scanned: String?, onBack: () -> Unit, onScan: () -> Unit, onDone: (String) -> Unit) {
    val vm = containerViewModel { ReceiveViewModel(it, scanned) }
    val s by vm.state.collectAsStateWithLifecycle()
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    val offer = s.offer
    if (offer == null) {
        ActionScreen("Receber item", onBack, actions = {
            MainButton("Continuar", vm::preview, enabled = s.complete, busy = s.busy)
            PlainButton("Escanear o QR do convite", onScan)
        }) {
            Text("Digite o código que o dono enviou. Se ele está com você, escaneie o QR no celular dele.", color = muted)
            SecretCodeField(s.code, "Código do convite", vm::onCode, onDone = vm::preview)
            ErrorText(s.error)
        }
        return
    }
    ActionScreen("Receber item", onBack, actions = {
        MainButton("Aceitar o item", { vm.accept(onDone) }, busy = s.busy)
        PlainButton("Agora não", onBack)
    }) {
        Text("Alguém quer transferir este item para você:")
        ItemPhoto(offer.item.photoId, maxPx = 1000, Modifier.fillMaxWidth().height(180.dp).clip(RoundedCornerShape(12.dp)))
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            offer.item.from.ifEmpty { null }?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = muted) }
            Text(offer.item.product.fullTitle(), style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Bold)
        }
        offer.notice?.let { OwnerNoticeBlock(it, null) }
        offer.seal?.let { SealBlock(it) } ?: NoteBox(null, "Não foi possível conferir o selo agora.")
        Text("Aceite só com o item em mãos. Confira se o número da etiqueta é o mesmo.", style = MaterialTheme.typography.bodyMedium, color = muted)
        ErrorText(s.error)
    }
}

// ---------------- 13. devolver ----------------

@Composable
fun ReleaseScreen(id: String, onBack: () -> Unit, onDone: () -> Unit) {
    val vm = containerViewModel { MyItemViewModel(it, id) }
    val state by vm.state.collectAsStateWithLifecycle()
    val busy by vm.busy.collectAsStateWithLifecycle()
    val error by vm.error.collectAsStateWithLifecycle()
    val gone by vm.gone.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { vm.refresh() }
    LaunchedEffect(gone) { if (gone) onDone() } // já não era desta conta: o resultado é o mesmo
    ActionScreen("Devolver à empresa", onBack, actions = {
        MainButton("Devolver o item", { vm.release(onDone) }, busy = busy)
        PlainButton("Cancelar", onBack)
    }) {
        (state as? Load.Ready)?.value?.let { Text(it.owned.item.product.fullTitle(), style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Medium) }
        Text("Você deixa de ser o dono. A empresa pode então emitir um código novo para o próximo comprador.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text("Isso não pode ser desfeito. Para ter o item de volta, você vai precisar do código novo.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        ErrorText(error)
    }
}
