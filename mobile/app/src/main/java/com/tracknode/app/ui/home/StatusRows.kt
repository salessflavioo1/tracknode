package com.tracknode.app.ui.home

import com.tracknode.app.domain.BlockchainStatus

/** Uma linha do card "Blockchain". [warn] pinta de atenção o que merece olho do operador. */
data class StatusRow(val label: String, val value: String, val warn: Boolean = false)

/**
 * Texto do card, sem nada de Compose (testável na JVM). O ponto é não sugerir que está tudo bem quando
 * não está: "fora do ar" e "provas pendentes" aparecem com todas as letras, nunca como traço neutro.
 */
fun statusRows(s: BlockchainStatus): List<StatusRow> = buildList {
    add(StatusRow("Integração", if (s.enabled) "Ligada" else "Desligada", warn = !s.enabled))
    if (s.enabled) {
        add(StatusRow("Rede", if (s.reachable) "Acessível" else "Fora do ar", warn = !s.reachable))
        add(StatusRow("Contrato verificado", if (!s.reachable) "—" else if (s.contractVerified) "Sim" else "Não", warn = s.reachable && !s.contractVerified))
        add(StatusRow("Bloco atual", s.currentBlock?.toString() ?: "—"))
    }
    add(StatusRow("Provas registradas", s.registeredProofs.toString()))
    add(StatusRow("Provas pendentes", s.pendingProofs.toString(), warn = s.pendingProofs > 0))
    add(StatusRow("Tentativas com falha", s.registrationFailures.toString(), warn = s.registrationFailures > 0))
}

/** Frase de uma linha para quem não vai ler a tabela. */
fun statusHeadline(s: BlockchainStatus): String = when {
    !s.enabled -> "Integração desligada: as provas ficam só no TrackNode."
    !s.reachable -> "Blockchain fora do ar: os eventos continuam sendo criados e as provas serão registradas depois."
    !s.contractVerified -> "A rede responde, mas não há contrato no endereço configurado."
    s.pendingProofs > 0 -> "Blockchain no ar. ${s.pendingProofs} ${if (s.pendingProofs == 1L) "prova aguarda" else "provas aguardam"} o registro."
    else -> "Blockchain no ar e todas as provas registradas."
}
