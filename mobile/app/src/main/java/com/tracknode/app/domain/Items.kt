package com.tracknode.app.domain

import java.text.Normalizer

private val ACCENTS = Regex("\\p{Mn}+")

private fun normalized(text: String): String = Normalizer.normalize(text, Normalizer.Form.NFD).replace(ACCENTS, "").lowercase()

/** Parte do código, do nome, da coleção ou do lote, sem diferenciar maiúsculas nem acentos. Busca vazia devolve tudo. */
fun List<Product>.search(text: String): List<Product> {
    val wanted = normalized(text.trim())
    if (wanted.isEmpty()) return this
    return filter { p -> listOfNotNull(p.sku, p.name, p.collection, p.lotCode).any { normalized(it).contains(wanted) } }
}

/** "22 de 50", "320" quando a tiragem não tem limite, ou nulo no produto avulso. */
fun Product.numberText(): String? = serialNumber?.let { n -> editionSize?.let { "$n de $it" } ?: "$n" }

/** Nome na lista: "Jaqueta X  22/50". */
fun Product.shortTitle(): String = listOfNotNull(name, serialNumber?.let { n -> editionSize?.let { "$n/$it" } ?: "$n" }).joinToString("  ")

/** Linha de apoio da lista: "Inverno 2027, tamanho M". O último atributo é o que muda de item para item, como no painel. */
fun Product.subtitle(): String = if (serialNumber == null) skuAndLot() else detailsText(attributes.takeLast(1)).ifEmpty { sku }

/** O mesmo com todos os atributos, para o detalhe. */
fun Product.fullDetails(): String = detailsText(attributes)

/** Os atributos sem a coleção, que a tela pública já mostra junto do nome da empresa. */
fun Product.attributesText(): String = copy(collection = null).fullDetails()

/** "Ateliê Norte · Inverno 2027". */
fun PublicItem.fromText(): String = listOfNotNull(companyName, product.collection).joinToString(" · ")

private fun Product.detailsText(shown: List<Attribute>): String =
    (listOfNotNull(collection) + shown.map { "${it.name.lowercase()} ${it.value}" }).joinToString(", ")
