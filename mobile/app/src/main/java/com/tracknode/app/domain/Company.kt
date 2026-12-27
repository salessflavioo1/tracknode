package com.tracknode.app.domain

/** Etapa escolhida pela empresa, com o nome que ela usa. */
data class Step(val status: String, val label: String)

/** O que muda de empresa para empresa: como ela chama os itens e as etapas. */
data class Company(val itemLabel: String, val itemLabelPlural: String, val steps: List<Step>) {
    /** Nome da etapa para a equipe: o da empresa, ou o padrão. */
    fun stageLabel(status: String): String = steps.firstOrNull { it.status == status }?.label ?: EVENT_STATUS_LABEL.labelOf(status)

    /** Etapas oferecidas no registro. Lista vazia = todas; "Criado" nasce com o item e nunca é registrada à mão. */
    val offeredStages: List<String>
        get() = OPTIONAL_STAGES.filter { s -> steps.isEmpty() || steps.any { it.status == s } } + ALWAYS_OFFERED

    /** Onde o item está. Sem a última etapa (servidor antigo, item sem eventos), vale o status geral do produto. */
    fun stageOf(p: Product): String = p.lastStatus?.let(::stageLabel) ?: PRODUCT_STATUS_LABEL.labelOf(p.currentStatus)

    companion object {
        val DEFAULT = Company("Item", "Itens", emptyList())
    }
}

/** Ordem da cadeia, a mesma do painel. */
val OPTIONAL_STAGES = listOf("MANUFACTURED", "PICKED_UP", "IN_TRANSIT", "ARRIVED_AT_HUB", "STORED", "OUT_FOR_DELIVERY", "DELIVERED", "SOLD")
private val ALWAYS_OFFERED = listOf("RETURNED", "CANCELLED")
