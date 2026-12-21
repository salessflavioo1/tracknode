/** Exploradores da Ethereum por chain id: as redes de hml (Sepolia) e de produção (mainnet), docs/runbook.md. */
const EXPLORERS: Readonly<Record<number, string>> = {
  1: 'https://etherscan.io',
  11155111: 'https://sepolia.etherscan.io',
}

const TX_HASH = /^0x[0-9a-fA-F]{64}$/

/**
 * Página da transação no explorador, para conferir a prova fora do nosso servidor. null quando a rede não
 * tem explorador conhecido ou o hash não tem o formato de uma transação (nunca monta URL com texto qualquer).
 */
export function txExplorerUrl(chainId: number | null, txHash: string): string | null {
  const base = chainId === null ? undefined : EXPLORERS[chainId]
  return base !== undefined && TX_HASH.test(txHash) ? `${base}/tx/${txHash}` : null
}
