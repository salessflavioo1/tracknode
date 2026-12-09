package com.tracknode.app.core

import java.time.Instant
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import kotlin.math.abs
import kotlin.math.floor
import kotlin.math.roundToLong

private val UTC_FORMAT: DateTimeFormatter = DateTimeFormatter.ofPattern("dd/MM/yyyy · HH:mm 'UTC'").withZone(ZoneOffset.UTC)

/** "2026-12-05T11:20:00.123456Z" -> "05/12/2026 · 11:20 UTC". Texto que não é data volta como veio. */
fun formatUtc(iso: String): String = try {
    UTC_FORMAT.format(Instant.parse(iso))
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
