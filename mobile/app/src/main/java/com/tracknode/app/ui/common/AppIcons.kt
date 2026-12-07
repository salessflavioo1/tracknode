package com.tracknode.app.ui.common

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.unit.dp
import com.tracknode.app.domain.Seal

/**
 * Ícones de traço (24×24, 2 px, pontas arredondadas) do desenho aprovado no Paper. Ficam aqui, desenhados à mão,
 * para não puxar o pacote inteiro de ícones estendidos só por meia dúzia de formas.
 */
object AppIcons {
    private fun stroke(name: String, vararg paths: String): ImageVector {
        val b = ImageVector.Builder(name, 24.dp, 24.dp, 24f, 24f)
        paths.forEach { d ->
            b.addPath(
                pathData = PathParser().parsePathString(d).toNodes(),
                stroke = SolidColor(Color.Black), strokeLineWidth = 2f, strokeLineCap = StrokeCap.Round, strokeLineJoin = StrokeJoin.Round,
            )
        }
        return b.build()
    }

    private const val SHIELD = "M12 3 5 6v6c0 4.5 3 8 7 9 4-1 7-4.5 7-9V6z"

    val Home = stroke("Home", "M3 11 12 4l9 7v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z")
    val Box = stroke("Box", "M12 3 4 7v10l8 4 8-4V7z", "M4 7l8 4 8-4", "M12 11v10")
    val Scan = stroke("Scan", "M4 9V6a2 2 0 0 1 2-2h3", "M15 4h3a2 2 0 0 1 2 2v3", "M20 15v3a2 2 0 0 1-2 2h-3", "M9 20H6a2 2 0 0 1-2-2v-3", "M8 12h8")
    val Person = stroke("Person", "M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M4 21c0-4 3.6-6 8-6s8 2 8 6")

    // Marca do TrackNode: três nós ligados.
    val Nodes = stroke("Nodes", "M11.1 8 7 15", "M12.9 8 17 15", "M12 7.4a1.4 1.4 0 1 0 0-2.8 1.4 1.4 0 0 0 0 2.8z", "M6 18.4a1.4 1.4 0 1 0 0-2.8 1.4 1.4 0 0 0 0 2.8z", "M18 18.4a1.4 1.4 0 1 0 0-2.8 1.4 1.4 0 0 0 0 2.8z")
    val Clock = stroke("Clock", "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", "M12 7.5V12l3 2")
    val Search = stroke("Search", "M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z", "m16 16 4.5 4.5")
    val Plus = stroke("Plus", "M12 5v14", "M5 12h14")
    val WifiOff = stroke("WifiOff", "M3 3l18 18", "M8.5 15.5a5 5 0 0 1 5.5-1", "M5 12a10 10 0 0 1 4-2.4", "M2 8.5a15 15 0 0 1 4-2.6", "M13.5 9.6A10 10 0 0 1 19 12", "M11 5a15 15 0 0 1 11 3.5", "M12 19h.01")

    val ShieldCheck = stroke("ShieldCheck", SHIELD, "m9 12 2 2 4-4")
    val ShieldClock = stroke("ShieldClock", SHIELD, "M12 8.5V12l2.5 1.5")
    val ShieldAlert = stroke("ShieldAlert", SHIELD, "m9.7 9.7 4.6 4.6", "m14.3 9.7-4.6 4.6")
    val ShieldDash = stroke("ShieldDash", SHIELD, "M9.5 12h5")

    val CircleCheck = stroke("CircleCheck", "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", "m8.5 12.2 2.4 2.4 4.6-5")
    val CircleCross = stroke("CircleCross", "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", "m9 9 6 6", "m15 9-6 6")

    fun forSeal(seal: Seal): ImageVector = when (seal) {
        Seal.INTACT -> ShieldCheck
        Seal.PENDING -> ShieldClock
        Seal.TAMPERED -> ShieldAlert
        Seal.NONE -> ShieldDash
    }
}
