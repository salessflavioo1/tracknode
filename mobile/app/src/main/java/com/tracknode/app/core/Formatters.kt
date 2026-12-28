package com.tracknode.app.core

import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import kotlin.math.abs
import kotlin.math.floor
import kotlin.math.roundToLong

private val MONTHS = listOf("jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez")

/** "Hoje, 14:32", "26 dez, 09:10" ou, em outro ano, "26 dez 2025, 09:10". No fuso do aparelho, como no painel. */
fun formatWhen(iso: String, zone: ZoneId = ZoneId.systemDefault(), now: Instant = Instant.now()): String = try {
    val at = Instant.parse(iso).atZone(zone)
    val today = now.atZone(zone).toLocalDate()
    val time = "%02d:%02d".format(java.util.Locale.ROOT, at.hour, at.minute)
    val day = "${at.dayOfMonth} ${MONTHS[at.monthValue - 1]}"
    when {
        at.toLocalDate() == today -> "Hoje, $time"
        at.year == today.year -> "$day, $time"
        else -> "$day ${at.year}, $time"
    }
} catch (_: DateTimeParseException) {
    iso
}

/** "27 dez 2026", no fuso do aparelho. */
fun formatDay(iso: String, zone: ZoneId = ZoneId.systemDefault()): String = try {
    Instant.parse(iso).atZone(zone).let { "${it.dayOfMonth} ${MONTHS[it.monthValue - 1]} ${it.year}" }
} catch (_: DateTimeParseException) {
    iso
}

/** Cinco casas decimais sem "-0.00000". */
fun fixed5(value: Double): String {
    val scaled = (abs(value) * 1e5).roundToLong()
    val sign = if (value < 0 && scaled > 0) "-" else ""
    val whole = floor(scaled / 1e5).toLong()
    return "$sign$whole.${(scaled % 100_000).toString().padStart(5, '0')}"
}

fun formatCoordinates(lat: Double, lon: Double, accuracyMeters: Double?): String {
    val base = "Local GPS: ${fixed5(lat)}, ${fixed5(lon)}"
    return if (accuracyMeters != null) "$base (±${kotlin.math.ceil(accuracyMeters).toLong()} m)" else base
}

/** Hash longo -> "9f3a1c…e07b52"; curto fica como está. */
fun shortHash(hash: String, edge: Int = 6): String =
    if (hash.length <= edge * 2 + 1) hash else "${hash.take(edge)}…${hash.takeLast(edge)}"

/** Instante do aparelho em ISO com microssegundos, como o back-end espera em recordedAt. */
fun nowIso(now: Instant = Instant.now()): String = DateTimeFormatter.ISO_INSTANT.format(now)
