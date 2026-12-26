package com.tracknode.app.domain

/** Exploradores da Ethereum por chain id, os mesmos da página pública (frontend, `explorer.ts`). */
private val EXPLORERS = mapOf(1L to "https://etherscan.io", 11_155_111L to "https://sepolia.etherscan.io")

private val TX_HASH = Regex("0x[0-9a-fA-F]{64}")

/** Página da transação no Etherscan; nulo sem rede conhecida ou se o texto não é uma transação (nunca monta URL com texto qualquer). */
fun txExplorerUrl(chainId: Long?, txHash: String?): String? {
    val base = EXPLORERS[chainId] ?: return null
    return if (txHash != null && TX_HASH.matches(txHash)) "$base/tx/$txHash" else null
}
