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
 * Ícones de traço (24×24, 2 px, pontas arredondadas) do protótipo aprovado (`docs/prototipo/`). Ficam aqui, desenhados à mão,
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

    val Qr = stroke("Qr", "M4 4h6v6H4z", "M14 4h6v6h-6z", "M4 14h6v6H4z", "M14 14h2v2h-2z", "M20 14v2", "M14 20h2", "M20 20h-1")
    val Share = stroke("Share", "M12 15V4", "m8 8 4-4 4 4", "M5 13v5a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-5")
    val ArrowUpRight = stroke("ArrowUpRight", "M7 17 17 7", "M8 7h9v9")
    val Print = stroke("Print", "M7 9V4h10v5", "M7 17H5a1 1 0 0 1-1-1v-6a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1h-2", "M7 14h10v6H7z")

    val Clock = stroke("Clock", "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", "M12 7.5V12l3 2")
    val Search = stroke("Search", "M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z", "m16 16 4.5 4.5")
    val Back = stroke("Back", "M9 14 4 9l5-5", "M4 9h10a6 6 0 0 1 0 12h-3")
    val Gift = stroke("Gift", "M4 8h16v4H4z", "M12 8v13", "M18.5 12v7a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-7", "M7.5 8a2.5 2.5 0 0 1 0-5C11 3 12 8 12 8s1-5 4.5-5a2.5 2.5 0 0 1 0 5")
    val Picture = stroke("Picture", "M5 4h14a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z", "M9 10.5a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3z", "m20 15-4-4L7 20")
    val Warning = stroke("Warning", "M12 4 2.5 20h19z", "M12 10v4.5", "M12 17.4v.1")
    val History = stroke("History", "M3.5 12a8.5 8.5 0 1 0 2.8-6.3L3.5 8", "M3.5 3.5V8H8", "M12 7.5V12l3 2")
    val Lock = stroke("Lock", "M6 11h12a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1z", "M8 11V7.5a4 4 0 0 1 8 0V11")
    val Key = stroke("Key", "M15.5 14a5.5 5.5 0 1 0-5.2-3.7L3 17.6V21h3.4v-2.2h2.2v-2.2h2.2l1.9-1.9a5.5 5.5 0 0 0 2.8-.7z", "M16.5 7.5v.01")
    val Document = stroke("Document", "M14 3H7a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h10a1 1 0 0 0 1-1V7z", "M14 3v4h4", "M9 12h6", "M9 16h6")
    val Leave = stroke("Leave", "M9 21H5a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h4", "m16 16 4-4-4-4", "M20 12H9")
    val Trash = stroke("Trash", "M4 7h16", "M18 7l-1 13a1 1 0 0 1-1 1H8a1 1 0 0 1-1-1L6 7", "M9 7V4h6v3", "M10 11v6", "M14 11v6")
    val MailOff = stroke("MailOff", "M21 12V6a1 1 0 0 0-1-1H4a1 1 0 0 0-1 1v12a1 1 0 0 0 1 1h9", "m3.5 6.5 8.5 6 8.5-6", "m17 16 4 4", "m21 16-4 4")
    val Close = stroke("Close", "M6 6l12 12", "M18 6 6 18")
    val Checklist = stroke("Checklist", "m4 6.5 1.5 1.5L8 5.5", "m4 13.5 1.5 1.5L8 12.5", "M12 7h8", "M12 14h8", "M12 20h8", "M5 20h1")
    val Pin = stroke("Pin", "M12 21c4-4.5 6.5-7.7 6.5-11a6.5 6.5 0 1 0-13 0c0 3.3 2.5 6.5 6.5 11z", "M12 12.2a2.2 2.2 0 1 0 0-4.4 2.2 2.2 0 0 0 0 4.4z")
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
