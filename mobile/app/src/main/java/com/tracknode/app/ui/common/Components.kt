package com.tracknode.app.ui.common

import com.tracknode.app.R
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.foundation.clickable
import androidx.compose.ui.unit.em
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.res.painterResource
import androidx.compose.foundation.Image
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.sp
import androidx.compose.ui.unit.dp
import com.tracknode.app.core.formatCoordinates
import com.tracknode.app.core.formatWhen
import com.tracknode.app.core.shortHash
import com.tracknode.app.domain.EventCheck
import com.tracknode.app.domain.PendingEvent
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.SealCopy
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.ui.theme.SealColors

fun Seal.color(): Color = when (this) {
    Seal.INTACT -> SealColors.Intact
    Seal.PENDING -> SealColors.Pending
    Seal.TAMPERED -> SealColors.Tampered
    Seal.NONE -> SealColors.None
}

@Composable
fun LoadingBox(modifier: Modifier = Modifier) {
    Box(modifier.fillMaxWidth().padding(24.dp), contentAlignment = Alignment.Center) {
        CircularProgressIndicator(Modifier.semantics { contentDescription = "Carregando" })
    }
}

@Composable
fun ErrorWithRetry(message: String, onRetry: () -> Unit, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxWidth().padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(message, color = MaterialTheme.colorScheme.error)
        Button(onClick = onRetry) { Text("Tentar de novo") }
    }
}

/**
 * Cabeçalho de tela. Raiz de aba ([large]): título grande em negrito. Tela interna: voltar + título médio.
 * A barra de status é respeitada aqui.
 */
@Composable
fun ScreenHeader(title: String, onBack: (() -> Unit)? = null, large: Boolean = false, actions: @Composable () -> Unit = {}) {
    Row(
        Modifier.fillMaxWidth().statusBarsPadding().height(64.dp).padding(start = if (onBack != null) 4.dp else 24.dp, end = if (large) 16.dp else 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Voltar") }
        }
        Text(
            title,
            style = if (large) MaterialTheme.typography.headlineMedium else MaterialTheme.typography.titleLarge,
            fontWeight = if (large) FontWeight.Bold else FontWeight.Medium,
            modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis,
        )
        actions()
    }
}

/** Rótulo de seção em versalete (ORIGEM, BLOCKCHAIN…): organiza a tela sem caixas. */
@Composable
fun SectionLabel(text: String, modifier: Modifier = Modifier) {
    Text(
        text.uppercase(), modifier = modifier, color = MaterialTheme.colorScheme.onSurfaceVariant,
        fontSize = 12.sp, fontWeight = FontWeight.Medium, letterSpacing = 0.96.sp,
    )
}

/** Opção selecionada em azul com borda (além do ✓, que marca por forma). */
@Composable
fun appChipColors() = FilterChipDefaults.filterChipColors(
    selectedContainerColor = MaterialTheme.colorScheme.primaryContainer,
    selectedLabelColor = MaterialTheme.colorScheme.onPrimaryContainer,
    selectedLeadingIconColor = MaterialTheme.colorScheme.onPrimaryContainer,
)

@Composable
fun appChipBorder(selected: Boolean) = FilterChipDefaults.filterChipBorder(
    enabled = true, selected = selected, selectedBorderColor = MaterialTheme.colorScheme.primary, selectedBorderWidth = 1.5.dp,
)

/** Etiqueta pequena de estado (ex.: "Em armazém", perfil do usuário). */
@Composable
fun StatusChip(text: String, modifier: Modifier = Modifier) {
    Surface(modifier, color = MaterialTheme.colorScheme.secondaryContainer, shape = RoundedCornerShape(8.dp)) {
        Text(text, Modifier.padding(horizontal = 10.dp, vertical = 3.dp), color = MaterialTheme.colorScheme.onSecondaryContainer, fontSize = 13.sp, fontWeight = FontWeight.Medium)
    }
}

/** Aviso discreto de contexto (ex.: sem conexão). */
@Composable
fun InfoBanner(text: String, modifier: Modifier = Modifier, color: Color = MaterialTheme.colorScheme.tertiary) {
    Surface(modifier.fillMaxWidth(), color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(12.dp)) {
        Row(Modifier.padding(horizontal = 14.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.size(8.dp).background(color, CircleShape))
            Text(text, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurface)
        }
    }
}

/** Estado offline do detalhe: ocupa o lugar do selo, porque sem rede não há o que conferir. */
@Composable
fun OfflineBlock(modifier: Modifier = Modifier) {
    Surface(modifier.fillMaxWidth(), color = MaterialTheme.colorScheme.secondaryContainer, shape = RoundedCornerShape(16.dp)) {
        Row(Modifier.padding(16.dp), horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(AppIcons.WifiOff, null, modifier = Modifier.size(24.dp))
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text("Sem conexão", style = MaterialTheme.typography.titleMedium)
                Text("Dados salvos neste aparelho. Eventos novos entram na fila e são enviados depois.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

/** Selo de integridade: a PALAVRA diz o resultado e a cor só reforça. Aparece uma vez por tela. */
@Composable
fun SealBlock(seal: Seal, modifier: Modifier = Modifier, detail: String = SealCopy.summary(seal)) {
    Surface(modifier.fillMaxWidth().semantics { contentDescription = "Selo de integridade: ${SealCopy.title(seal)}" }, color = seal.color(), shape = RoundedCornerShape(16.dp)) {
        Row(Modifier.padding(16.dp), horizontalArrangement = Arrangement.spacedBy(14.dp), verticalAlignment = Alignment.Top) {
            Icon(AppIcons.forSeal(seal), contentDescription = null, tint = Color.White, modifier = Modifier.size(28.dp))
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(SealCopy.title(seal), color = Color.White, style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Bold)
                Text(detail, color = Color.White, style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

/** Cabeçalho da linha do tempo: título e contagem. */
@Composable
fun TimelineHeader(count: Int, waiting: Int = 0) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.Bottom) {
        Text("Histórico", style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f))
        Text(if (waiting > 0) "$waiting aguardando envio" else "$count ${if (count == 1) "etapa" else "etapas"}", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

/** Uma etapa da linha do tempo: trilho vertical com marcador à esquerda, conteúdo à direita. */
@Composable
private fun TimelineRow(marker: Color, hollow: Boolean, last: Boolean, content: @Composable () -> Unit) {
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min), horizontalArrangement = Arrangement.spacedBy(14.dp)) {
        Column(Modifier.width(14.dp).fillMaxHeight().padding(top = 5.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            Box(Modifier.size(12.dp).then(if (hollow) Modifier.border(2.dp, marker, CircleShape) else Modifier.background(marker, CircleShape)))
            if (!last) Box(Modifier.width(2.dp).weight(1f).background(MaterialTheme.colorScheme.outlineVariant))
        }
        Column(Modifier.weight(1f).padding(bottom = if (last) 0.dp else 22.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) { content() }
    }
}

/**
 * Uma etapa do histórico: nome, quando e onde, e a situação da prova. O toque abre o resto (descrição, GPS, hash e transação).
 *
 * Antes de conferir, o escudo é cinza (registrado, mas não verificado) ou âmbar (sem registro). Verde só depois do veredito:
 * um evento adulterado nunca pode parecer aprovado.
 */
@Composable
fun EventCard(event: TimelineEvent, stage: String, check: EventCheck?, txUrl: String?, onTxOpened: () -> Unit, last: Boolean = false) {
    val scheme = MaterialTheme.colorScheme
    var open by rememberSaveable(event.id) { mutableStateOf(false) }
    val verdict = check?.seal
    val color = when {
        verdict != null -> verdict.color()
        event.onChainTxHash == null -> SealColors.Pending
        else -> scheme.outline
    }
    val proof = when {
        verdict == Seal.TAMPERED -> "Não confere com a prova"
        verdict != null -> SealCopy.title(verdict)
        event.onChainTxHash == null -> "Prova pendente"
        else -> "Prova registrada, ainda não verificada"
    }
    TimelineRow(if (verdict == Seal.TAMPERED) color else scheme.onSurface, hollow = false, last = last) {
        Row(
            Modifier.fillMaxWidth().clickable(onClickLabel = if (open) "Fechar os detalhes" else "Ver os detalhes", role = Role.Button) { open = !open },
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(stage, style = MaterialTheme.typography.titleMedium)
                Text(listOfNotNull(formatWhen(event.timestamp), event.location).joinToString(", "), style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
                // O problema se lê sem tocar em nada: nunca só pela cor nem escondido nos detalhes.
                if (verdict != null && verdict != Seal.INTACT) SectionLabelColored(proof, color)
            }
            Icon(AppIcons.forSeal(verdict ?: if (event.onChainTxHash == null) Seal.PENDING else Seal.NONE), contentDescription = proof, tint = color, modifier = Modifier.size(22.dp))
        }
        if (open) EventDetails(event, proof, txUrl, onTxOpened)
    }
}

@Composable
private fun EventDetails(event: TimelineEvent, proof: String, txUrl: String?, onTxOpened: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    Column(Modifier.padding(top = 6.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        event.description?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant) }
        if (event.latitude != null && event.longitude != null) {
            Text(formatCoordinates(event.latitude, event.longitude, event.accuracyMeters), style = MaterialTheme.typography.bodySmall, color = scheme.onSurfaceVariant)
        }
        Text(proof, style = MaterialTheme.typography.bodySmall, color = scheme.onSurfaceVariant)
        Text("Prova  ${event.proofHash?.let { shortHash(it) } ?: "—"}", style = MaterialTheme.typography.labelMedium, fontFamily = FontFamily.Monospace)
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            if (txUrl != null && event.onChainTxHash != null) {
                Text("On-chain", style = MaterialTheme.typography.labelMedium, fontFamily = FontFamily.Monospace)
                TxLink(shortHash(event.onChainTxHash), txUrl, onTxOpened)
            } else {
                Text("On-chain  ${event.onChainTxHash?.let { shortHash(it) } ?: "pendente"}", style = MaterialTheme.typography.labelMedium, fontFamily = FontFamily.Monospace)
            }
        }
    }
}

/** Transação que abre no Etherscan, no navegador: a prova conferida fora do nosso servidor. */
@Composable
private fun TxLink(label: String, url: String, onOpened: () -> Unit) {
    val uriHandler = LocalUriHandler.current
    val color = MaterialTheme.colorScheme.primary
    Row(
        // runCatching: aparelho sem navegador não pode derrubar o app.
        Modifier.clickable(onClickLabel = "Ver a transação no Etherscan", role = Role.Button) { runCatching { uriHandler.openUri(url) }.onSuccess { onOpened() } }.padding(vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelMedium, fontFamily = FontFamily.Monospace, color = color, textDecoration = TextDecoration.Underline)
        Icon(AppIcons.ArrowUpRight, contentDescription = null, tint = color, modifier = Modifier.size(14.dp))
    }
}

@Composable
private fun SectionLabelColored(text: String, color: Color) {
    Text(text.uppercase(), color = color, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, letterSpacing = 0.96.sp)
}

/** Evento criado sem rede, ainda na fila: marcador vazado âmbar ("aguardando") ou vermelho se o servidor recusou. */
@Composable
fun PendingEventCard(event: PendingEvent, stage: String, last: Boolean = false) {
    val scheme = MaterialTheme.colorScheme
    TimelineRow(if (event.rejection != null) scheme.error else scheme.tertiary, hollow = true, last = last) {
        val color = if (event.rejection != null) scheme.error else scheme.tertiary
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Icon(if (event.rejection != null) AppIcons.CircleCross else AppIcons.Clock, null, tint = color, modifier = Modifier.size(14.dp))
            SectionLabelColored(if (event.rejection != null) "Não enviado" else "Aguardando envio", color)
        }
        Text(stage, style = MaterialTheme.typography.titleMedium)
        Text(listOfNotNull(formatWhen(event.recordedAt), event.location, "neste aparelho").joinToString(", "), style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
        if (event.rejection != null) Text(event.rejection, color = scheme.error, style = MaterialTheme.typography.bodyMedium)
        else Text("Será enviado quando a conexão voltar.", style = MaterialTheme.typography.bodyMedium, color = scheme.onSurfaceVariant)
    }
}

@Composable
fun Gap(height: Int = 8) = Spacer(Modifier.height(height.dp))

@Composable
fun Fill(content: @Composable () -> Unit) = Box(Modifier.fillMaxSize()) { content() }

/** A marca original do projeto (a mesma da página pública), com as cores próprias: sem tingir. */
@Composable
fun BrandMark(size: androidx.compose.ui.unit.Dp) {
    Image(painterResource(R.drawable.ic_brand), contentDescription = null, modifier = Modifier.size(size))
}

/** Fonte de destaque da web (--font-display): logotipo e número do item. */
val BrandFont = FontFamily(Font(R.font.space_grotesk_bold, FontWeight.Bold))

/** "7 de 50": o número do item em destaque. */
@Composable
fun ItemNumber(serial: Int, edition: Int?) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Text("$serial", Modifier.alignByBaseline(), fontSize = 48.sp, lineHeight = 52.sp, fontFamily = BrandFont, fontWeight = FontWeight.Bold)
        edition?.let { Text("de $it", Modifier.alignByBaseline(), fontSize = 20.sp, fontFamily = BrandFont, color = MaterialTheme.colorScheme.onSurfaceVariant) }
    }
}

/** Nome com "Node" na cor primária. [large]: marca em cima do nome (login); senão, lado a lado (Início). */
@Composable
fun BrandWordmark(large: Boolean = false) {
    val scheme = MaterialTheme.colorScheme
    val name = androidx.compose.ui.text.buildAnnotatedString {
        append("Track")
        pushStyle(androidx.compose.ui.text.SpanStyle(color = scheme.primary))
        append("Node")
    }
    if (large) {
        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            BrandMark(56.dp)
            Text(name, style = MaterialTheme.typography.displaySmall, fontFamily = BrandFont, fontWeight = FontWeight.Bold, letterSpacing = (-0.01).em)
        }
    } else {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            BrandMark(32.dp)
            Text(name, style = MaterialTheme.typography.titleLarge, fontFamily = BrandFont, fontWeight = FontWeight.Bold, letterSpacing = (-0.01).em)
        }
    }
}
