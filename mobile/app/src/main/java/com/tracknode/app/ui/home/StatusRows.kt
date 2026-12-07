package com.tracknode.app.ui.home

import com.tracknode.app.domain.BlockchainStatus

/** Uma linha do card "Blockchain". [warn] pinta de atenção o que merece olho do operador. */
data class StatusRow(val label: String, val value: String, val warn: Boolean = false)

/**
 * Linhas da tabela, sem nada de Compose (testável na JVM). O ponto é não sugerir que está tudo bem quando
 * não está: "inacessível" e "provas pendentes" aparecem com todas as letras. O que não dá para saber sem
 * rede (contrato, bloco) não é listado.
 */
fun statusRows(s: BlockchainStatus): List<StatusRow> = buildList {
    if (!s.enabled) add(StatusRow("Integração", "Desligada", warn = true))
    if (s.enabled) {
        add(StatusRow("Rede", if (s.reachable) "Acessível" else "Inacessível", warn = !s.reachable))
        if (s.reachable) {
            add(StatusRow("Contrato verificado", if (s.contractVerified) "Sim" else "Não", warn = !s.contractVerified))
            add(StatusRow("Bloco atual", s.currentBlock?.toString() ?: "—"))
        }
    }
    add(StatusRow("Provas registradas", s.registeredProofs.toString()))
    add(StatusRow("Provas pendentes", s.pendingProofs.toString(), warn = s.pendingProofs > 0))
    add(StatusRow("Tentativas com falha", s.registrationFailures.toString(), warn = s.registrationFailures > 0))
}

/** Frase de estado no topo do Início: [ok] decide o marcador ("Tudo em dia" ou "Atenção"). */
data class StatusSummary(val ok: Boolean, val title: String, val detail: String? = null)

fun statusSummary(s: BlockchainStatus): StatusSummary = when {
    !s.enabled -> StatusSummary(false, "Integração desligada", "As provas ficam só no TrackNode.")
    !s.reachable -> StatusSummary(false, "Blockchain fora do ar", "Os eventos continuam sendo gravados. As provas são registradas quando a rede voltar.")
    !s.contractVerified -> StatusSummary(false, "Contrato não encontrado", "A rede responde, mas não há contrato no endereço configurado.")
    s.pendingProofs > 0 -> StatusSummary(true, "Blockchain no ar", "${s.pendingProofs} ${if (s.pendingProofs == 1L) "prova aguarda" else "provas aguardam"} o registro.")
    else -> StatusSummary(true, "Blockchain no ar e todas as provas registradas")
}
