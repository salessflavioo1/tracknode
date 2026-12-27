package com.tracknode.app.domain

import java.text.Normalizer

private val ACCENTS = Regex("\\p{Mn}+")

private fun normalized(text: String): String = Normalizer.normalize(text, Normalizer.Form.NFD).replace(ACCENTS, "").lowercase()

/** O lote contém o texto digitado, sem diferenciar maiúsculas nem acentos. O filtro da API só aceita o lote idêntico. */
fun Product.matchesLot(text: String): Boolean = lotCode?.let { normalized(it).contains(normalized(text.trim())) } ?: false
