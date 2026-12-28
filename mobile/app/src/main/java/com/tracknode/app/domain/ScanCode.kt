package com.tracknode.app.domain

sealed interface ScannedCode {
    /** QR do TrackNode (ou UUID puro): abre o produto direto. */
    data class ProductId(val id: String) : ScannedCode

    /** Convite de transferência mostrado por outro celular. */
    data class Invite(val code: String) : ScannedCode

    /** Qualquer outro texto (EAN-13, SKU digitado): vira busca por SKU no servidor. */
    data class Sku(val sku: String) : ScannedCode

    data object Empty : ScannedCode
}

private const val UUID_RE = "[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}"
private val RAW_ID = Regex("^$UUID_RE$")

// https://host[/prefixo]/v/{uuid}[/][?query|#fragmento]: o endereço impresso no QR (também aberto por App Link).
private val URL_ID = Regex("^https?://[^/\\s?#]+(?:/[^\\s?#]*)?/v/($UUID_RE)/?(?:[?#]\\S*)?$")

fun parseScannedCode(raw: String): ScannedCode {
    val text = raw.trim()
    if (text.isEmpty()) return ScannedCode.Empty
    if (RAW_ID.matches(text)) return ScannedCode.ProductId(text.lowercase())
    URL_ID.matchEntire(text)?.let { return ScannedCode.ProductId(it.groupValues[1].lowercase()) }
    parseInvite(text)?.let { return ScannedCode.Invite(it) }
    return ScannedCode.Sku(text)
}
