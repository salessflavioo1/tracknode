package com.tracknode.app.domain

/** Estágios e status exatamente como o back-end os emite (event.transitions / product.Status). */
val STAGE_LABEL: Map<String, String> = mapOf(
    "ORIGIN" to "Origem",
    "TRANSPORT" to "Transporte",
    "RECEIPT" to "Recebimento",
    "DELIVERY" to "Entrega",
    "EXCEPTION" to "Exceção",
)

val EVENT_STATUS_LABEL: Map<String, String> = mapOf(
    "CREATED" to "Criado",
    "MANUFACTURED" to "Fabricado",
    "PICKED_UP" to "Coletado",
    "IN_TRANSIT" to "Em trânsito",
    "ARRIVED_AT_HUB" to "Chegou ao centro",
    "STORED" to "Armazenado",
    "OUT_FOR_DELIVERY" to "Saiu para entrega",
    "DELIVERED" to "Entregue",
    "SOLD" to "Vendido",
    "RETURNED" to "Devolvido",
    "CANCELLED" to "Cancelado",
)

val PRODUCT_STATUS_LABEL: Map<String, String> = mapOf(
    "CREATED" to "Criado",
    "IN_PRODUCTION" to "Em produção",
    "IN_TRANSIT" to "Em trânsito",
    "IN_WAREHOUSE" to "Em armazém",
    "DELIVERED" to "Entregue",
    "SOLD" to "Vendido",
    "RETURNED" to "Devolvido",
    "CANCELLED" to "Cancelado",
)

/** Valor desconhecido aparece como veio, nunca como "null". */
fun Map<String, String>.labelOf(key: String): String = this[key] ?: key

fun eventTitle(stage: String, status: String): String =
    "${STAGE_LABEL.labelOf(stage)} · ${EVENT_STATUS_LABEL.labelOf(status)}"

data class EventStatusOption(val status: String, val stage: String)

/** Ordem da cadeia, agrupada por etapa na tela "Registrar evento". */
val EVENT_STATUS_OPTIONS: List<EventStatusOption> = listOf(
    EventStatusOption("CREATED", "ORIGIN"),
    EventStatusOption("MANUFACTURED", "ORIGIN"),
    EventStatusOption("PICKED_UP", "TRANSPORT"),
    EventStatusOption("IN_TRANSIT", "TRANSPORT"),
    EventStatusOption("OUT_FOR_DELIVERY", "TRANSPORT"),
    EventStatusOption("ARRIVED_AT_HUB", "RECEIPT"),
    EventStatusOption("STORED", "RECEIPT"),
    EventStatusOption("DELIVERED", "DELIVERY"),
    EventStatusOption("RETURNED", "EXCEPTION"),
    EventStatusOption("CANCELLED", "EXCEPTION"),
)

object SealCopy {
    fun title(seal: Seal): String = when (seal) {
        Seal.INTACT -> "Íntegro"
        Seal.PENDING -> "Prova pendente"
        Seal.TAMPERED -> "Adulterado"
        Seal.NONE -> "Sem eventos"
    }

    /** [tamperedEvents] só importa no selo Adulterado; 0 = não se sabe quais eventos falharam. */
    fun summary(seal: Seal, tamperedEvents: Int = 0): String = when (seal) {
        Seal.INTACT -> "Prova local conferida e registro na blockchain confirmado."
        Seal.PENDING -> "Prova local conferida; confirmação na blockchain pendente."
        Seal.TAMPERED -> when (tamperedEvents) {
            0 -> "Os dados atuais não conferem com a prova registrada."
            1 -> "1 evento não confere com a prova registrada."
            else -> "$tamperedEvents eventos não conferem com a prova registrada."
        } + " Não confie nos dados deste produto."
        Seal.NONE -> "Este produto ainda não tem eventos para verificar."
    }
}
