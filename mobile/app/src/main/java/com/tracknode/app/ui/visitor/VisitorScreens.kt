package com.tracknode.app.ui.visitor

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.core.formatWhen
import com.tracknode.app.domain.EVENT_STATUS_LABEL
import com.tracknode.app.domain.PublicItem
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.SealCopy
import com.tracknode.app.domain.attributesText
import com.tracknode.app.domain.fromText
import com.tracknode.app.domain.labelOf
import com.tracknode.app.domain.txExplorerUrl
import com.tracknode.app.ui.PublicItemViewModel
import com.tracknode.app.ui.PublicState
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.common.BrandWordmark
import com.tracknode.app.ui.common.ErrorWithRetry
import com.tracknode.app.ui.common.EventCard
import com.tracknode.app.ui.common.ItemNumber
import com.tracknode.app.ui.common.LoadingBox
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.common.SealBlock
import com.tracknode.app.ui.common.TimelineHeader
import com.tracknode.app.ui.containerViewModel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** Abertura do app para quem não entrou. */
@Composable
fun WelcomeScreen(onScan: () -> Unit, onTeam: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    Column(Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding().padding(24.dp)) {
        BrandWordmark()
        Column(
            Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(vertical = 24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp, androidx.compose.ui.Alignment.CenterVertically),
        ) {
            Icon(AppIcons.Scan, contentDescription = null, tint = scheme.primary, modifier = Modifier.size(56.dp))
            Text("Conheça a história do item", style = MaterialTheme.typography.headlineLarge, fontWeight = FontWeight.Bold)
            Text(
                "Escaneie o QR da etiqueta para ver de onde o item veio e por onde passou. Não precisa de conta.",
                style = MaterialTheme.typography.bodyLarge, color = scheme.onSurfaceVariant,
            )
        }
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(onClick = onScan, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Escanear QR") }
            OutlinedButton(onClick = onTeam, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Entrar como equipe") }
        }
    }
}

/** O mesmo que a página do QR mostra, sem conta. [onScanAnother] nulo: aberta de dentro das abas da equipe. */
@Composable
fun PublicItemScreen(productId: String, onBack: () -> Unit, onScanAnother: (() -> Unit)? = null) {
    val vm = containerViewModel { PublicItemViewModel(it, productId) }
    val state by vm.state.collectAsStateWithLifecycle()
    val photo by vm.photo.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Item", onBack)
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
            when (val s = state) {
                PublicState.Loading -> LoadingBox()
                is PublicState.Failed -> ErrorWithRetry(s.message, vm::load, Modifier.padding(horizontal = 8.dp))
                PublicState.NotRegistered -> Column(Modifier.padding(24.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("Sem registro", style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
                    Text("Este código não corresponde a nenhum item registrado no TrackNode. Confira a etiqueta com quem vendeu o item.", color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                is PublicState.Loaded -> {
                    ModelPhoto(photo)
                    ItemStory(s.item)
                }
            }
        }
        if (onScanAnother != null) OutlinedButton(
            onClick = onScanAnother, modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 24.dp, vertical = 12.dp).heightIn(min = 52.dp),
        ) { Text("Escanear outro") }
    }
}

@Composable
private fun ModelPhoto(bytes: ByteArray?) {
    // Abrir a imagem leva tempo: fora da thread da tela. Arquivo que não abre fica sem foto.
    val image by produceState<ImageBitmap?>(null, bytes) {
        value = bytes?.let { withContext(Dispatchers.Default) { BitmapFactory.decodeByteArray(it, 0, it.size)?.asImageBitmap() } }
    }
    image?.let {
        Image(it, contentDescription = "Foto do modelo", contentScale = ContentScale.Fit, modifier = Modifier.fillMaxWidth().height(220.dp).background(PHOTO_BACKGROUND))
        Text("Foto ilustrativa do modelo.", Modifier.padding(horizontal = 24.dp, vertical = 8.dp), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

/** O fundo claro da página pública: as fotos de produto costumam ter fundo branco. */
private val PHOTO_BACKGROUND = Color(0xFFDFE5EE)

@Composable
private fun ItemStory(item: PublicItem) {
    val scheme = MaterialTheme.colorScheme
    val p = item.product
    val checks = item.report.events.associateBy { it.eventId }
    Column(Modifier.padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            val muted = MaterialTheme.typography.bodyMedium
            item.fromText().ifEmpty { null }?.let { Text(it, style = muted, fontWeight = FontWeight.Medium, color = scheme.onSurfaceVariant) }
            p.serialNumber?.let { ItemNumber(it, p.editionSize) }
            Text(p.name, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
            p.attributesText().ifEmpty { null }?.let { Text(it, style = muted, color = scheme.onSurfaceVariant) }
            p.origin?.let { Text("Origem: $it", style = muted, color = scheme.onSurfaceVariant) }
            p.lotCode?.let { Text("Lote: $it", style = muted, color = scheme.onSurfaceVariant) }
            Text(p.sku, style = muted, fontFamily = FontFamily.Monospace, color = scheme.onSurfaceVariant)
            p.description?.let { Text(it, style = muted, color = scheme.onSurfaceVariant) }
        }
        val summary = SealCopy.summary(item.report.seal, item.report.events.count { it.seal == Seal.TAMPERED })
        SealBlock(item.report.seal, detail = "$summary Conferência: ${formatWhen(item.report.checkedAt)}.")
        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            TimelineHeader(item.events.size)
            if (item.events.isEmpty()) Text("Nenhuma etapa registrada.", color = scheme.onSurfaceVariant)
            item.events.forEachIndexed { i, e ->
                EventCard(e, EVENT_STATUS_LABEL.labelOf(e.status), checks[e.id], txExplorerUrl(item.chainId, e.onChainTxHash), onTxOpened = {}, last = i == item.events.lastIndex)
            }
        }
    }
}
