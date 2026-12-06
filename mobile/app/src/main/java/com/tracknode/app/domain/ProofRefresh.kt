package com.tracknode.app.domain

/** Esperas entre consultas enquanto há prova aguardando registro na blockchain; crescem e terminam: 3 s … 30 s (~80 s no total). */
private val PROOF_REFRESH_DELAYS_MS = longArrayOf(3_000, 5_000, 8_000, 13_000, 20_000, 30_000)

/** Quanto esperar antes da consulta de número [attempt] (a partir de 0), ou nulo quando já se tentou o bastante. */
fun proofRefreshDelayMs(attempt: Int): Long? = PROOF_REFRESH_DELAYS_MS.getOrNull(attempt)

/**
 * Eventos com prova gravada no servidor mas ainda sem transação on-chain: o registro é assíncrono e costuma sair em
 * segundos. Dados vindos do cache do aparelho não valem: consultar não traria nada novo.
 */
fun pendingProofIds(events: List<TimelineEvent>, fromCache: Boolean): Set<String> =
    if (fromCache) emptySet() else events.filter { it.proofHash != null && it.onChainTxHash == null }.mapTo(linkedSetOf()) { it.id }

/** Muda quando o conjunto de eventos ou o estado on-chain de algum deles muda; um veredito antigo só vale enquanto isto for igual. */
fun timelineFingerprint(events: List<TimelineEvent>): List<Pair<String, String?>> = events.map { it.id to it.onChainTxHash }
