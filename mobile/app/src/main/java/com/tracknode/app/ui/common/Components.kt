package com.tracknode.app.ui.common

import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.ui.unit.dp
import com.tracknode.app.core.formatCoordinates
import com.tracknode.app.core.formatUtc
import com.tracknode.app.core.shortHash
import com.tracknode.app.domain.EVENT_STATUS_LABEL
import com.tracknode.app.domain.EventCheck
import com.tracknode.app.domain.PendingEvent
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.SealCopy
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.domain.eventTitle
import com.tracknode.app.domain.labelOf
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

/** Cabeçalho de tela: título e, se houver, voltar. A barra de status é respeitada aqui. */
@Composable
fun ScreenHeader(title: String, onBack: (() -> Unit)? = null, actions: @Composable () -> Unit = {}) {
    Row(
        Modifier.fillMaxWidth().statusBarsPadding().height(64.dp).padding(start = if (onBack != null) 4.dp else 16.dp, end = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Voltar") }
        }
        Text(title, style = MaterialTheme.typography.titleLarge, modifier = Modifier.weight(1f), maxLines = 1)
        actions()
    }
}

/** Selo de integridade: a PALAVRA diz o resultado e a cor só reforça. */
@Composable
fun SealBlock(seal: Seal, modifier: Modifier = Modifier, detail: String = SealCopy.summary(seal)) {
    Surface(modifier.fillMaxWidth().semantics { contentDescription = "Selo de integridade: ${SealCopy.title(seal)}" }, color = seal.color(), shape = RoundedCornerShape(8.dp)) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(SealCopy.title(seal), color = Color.White, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            Text(detail, color = Color.White, style = MaterialTheme.typography.bodySmall)
        }
    }
}

@Composable
fun EventCard(event: TimelineEvent, check: EventCheck?) {
    Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(eventTitle(event.stage, event.status), style = MaterialTheme.typography.titleSmall)
            Text(listOfNotNull(event.location, formatUtc(event.timestamp)).joinToString(" · "), style = MaterialTheme.typography.bodySmall)
            event.description?.let { Text(it, style = MaterialTheme.typography.bodySmall) }
            if (event.latitude != null && event.longitude != null) {
                Text(formatCoordinates(event.latitude, event.longitude, event.accuracyMeters), style = MaterialTheme.typography.bodySmall)
            }
            Text("Prova: ${event.proofHash?.let { shortHash(it) } ?: "—"}", style = MaterialTheme.typography.labelSmall, fontFamily = FontFamily.Monospace)
            Text("On-chain: ${event.onChainTxHash?.let { shortHash(it) } ?: "pendente"}", style = MaterialTheme.typography.labelSmall, fontFamily = FontFamily.Monospace)
            check?.let { SealBlock(it.seal) }
        }
    }
}

@Composable
fun PendingEventCard(event: PendingEvent) {
    Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(EVENT_STATUS_LABEL.labelOf(event.status), style = MaterialTheme.typography.titleSmall)
            Text(listOfNotNull(event.location, formatUtc(event.recordedAt)).joinToString(" · "), style = MaterialTheme.typography.bodySmall)
            if (event.rejection != null) {
                Text("Não enviado: ${event.rejection}", color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium)
            } else {
                Text("Aguardando envio", color = MaterialTheme.colorScheme.tertiary, style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

@Composable
fun Gap(height: Int = 8) = Spacer(Modifier.height(height.dp))

@Composable
fun Fill(content: @Composable () -> Unit) = Box(Modifier.fillMaxSize()) { content() }

@Composable
fun BrandWordmark() {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Surface(color = MaterialTheme.colorScheme.primary, shape = RoundedCornerShape(8.dp), modifier = Modifier.size(28.dp)) {}
        Spacer(Modifier.size(10.dp))
        Text(
            androidx.compose.ui.text.buildAnnotatedString {
                append("Track")
                pushStyle(androidx.compose.ui.text.SpanStyle(color = MaterialTheme.colorScheme.primary))
                append("Node")
            },
            style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Bold,
        )
    }
}
