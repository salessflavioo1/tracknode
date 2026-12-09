package com.tracknode.app.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.unit.dp

// Paleta do protótipo (azul tech sobre ardósia). O app segue o tema do sistema.
private val Light = lightColorScheme(
    primary = Color(0xFF1F5BFF), onPrimary = Color.White,
    primaryContainer = Color(0xFFDCE6FF), onPrimaryContainer = Color(0xFF0A2A7A),
    secondaryContainer = Color(0xFFE2E8F0), onSecondaryContainer = Color(0xFF0F172A),
    tertiary = Color(0xFFB45309), error = Color(0xFFB91C1C),
    background = Color(0xFFF8FAFC), onBackground = Color(0xFF0F172A),
    surface = Color(0xFFF8FAFC), onSurface = Color(0xFF0F172A), onSurfaceVariant = Color(0xFF475569),
    outline = Color(0xFF64748B), outlineVariant = Color(0xFFCBD5E1),
    surfaceContainerLowest = Color.White, surfaceContainerLow = Color(0xFFF4F7FA), surfaceContainer = Color(0xFFF1F5F9),
    surfaceContainerHigh = Color(0xFFE9EEF4), surfaceContainerHighest = Color(0xFFE2E8F0),
)

private val Dark = darkColorScheme(
    primary = Color(0xFF8AB4FF), onPrimary = Color(0xFF002A78),
    primaryContainer = Color(0xFF1A3FA8), onPrimaryContainer = Color(0xFFDCE6FF),
    secondaryContainer = Color(0xFF334155), onSecondaryContainer = Color(0xFFE2E8F0),
    tertiary = Color(0xFFFCD34D), error = Color(0xFFFCA5A5),
    background = Color(0xFF0B1120), onBackground = Color(0xFFE2E8F0),
    surface = Color(0xFF0B1120), onSurface = Color(0xFFE2E8F0), onSurfaceVariant = Color(0xFFCBD5E1),
    outline = Color(0xFF94A3B8), outlineVariant = Color(0xFF334155),
    surfaceContainerLowest = Color(0xFF020617), surfaceContainerLow = Color(0xFF111827), surfaceContainer = Color(0xFF151E2E),
    surfaceContainerHigh = Color(0xFF1E293B), surfaceContainerHighest = Color(0xFF273449),
)

/** Cores dos selos. O TEXTO diz o resultado; a cor só reforça (e todas passam de 4.5:1 com texto branco). */
object SealColors {
    val Intact = Color(0xFF15803D)
    val Pending = Color(0xFFB45309)
    val Tampered = Color(0xFFB91C1C)
    val None = Color(0xFF475569)
}

private val AppShapes = Shapes(
    extraSmall = RoundedCornerShape(8.dp), small = RoundedCornerShape(8.dp), medium = RoundedCornerShape(12.dp),
    large = RoundedCornerShape(16.dp), extraLarge = RoundedCornerShape(28.dp),
)

@Composable
fun TrackNodeTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val scheme: ColorScheme = if (dark) Dark else Light
    MaterialTheme(colorScheme = scheme, shapes = AppShapes, content = content)
}
