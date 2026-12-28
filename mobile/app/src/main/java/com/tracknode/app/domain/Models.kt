package com.tracknode.app.domain

enum class Role(val label: String) {
    ADMIN("Administrador"),
    OPERATOR("Operador"),
    AUDITOR("Auditor"),

    /** Conta de cliente, sem empresa: só os próprios itens. */
    CUSTOMER("Cliente");

    /** O auditor só lê: cadastrar produto e registrar evento são ações de ADMIN e OPERATOR. */
    val canWrite: Boolean get() = this == ADMIN || this == OPERATOR
    val canManageUsers: Boolean get() = this == ADMIN
}

data class User(val id: String, val email: String, val role: Role, val active: Boolean)

data class Product(
    val id: String,
    val name: String,
    val sku: String,
    val origin: String?,
    val lotCode: String?,
    val description: String?,
    val currentStatus: String,
    // Só nos itens gerados de um modelo; nulos no produto avulso.
    val collection: String? = null,
    val serialNumber: Int? = null,
    /** Nulo com [serialNumber] preenchido = tiragem sem limite. */
    val editionSize: Int? = null,
    val attributes: List<Attribute> = emptyList(),
    /** Etapa do último evento (EVENT_STATUS). Nulo: sem eventos, ou ainda não se sabe. */
    val lastStatus: String? = null,
)

data class Attribute(val name: String, val value: String)

data class TimelineEvent(
    val id: String,
    val productId: String,
    val status: String,
    val stage: String,
    val location: String?,
    val description: String?,
    val timestamp: String,
    val latitude: Double?,
    val longitude: Double?,
    val accuracyMeters: Double?,
    val clientEventId: String,
    val recordedAt: String,
    /** Hash SHA-256 da prova gravada pelo servidor (64 hex). */
    val proofHash: String?,
    /** Transação on-chain; nulo = prova pendente. */
    val onChainTxHash: String?,
)

/** Veredito de integridade. O texto diz o resultado; a cor só reforça. */
enum class Seal { INTACT, PENDING, TAMPERED, NONE }

data class EventCheck(val eventId: String, val seal: Seal, val onChainChecked: Boolean)

data class VerificationReport(val seal: Seal, val checkedAt: String, val events: List<EventCheck>)

/** O que qualquer pessoa vê de um item ao escanear o QR, sem conta. */
data class PublicItem(
    val product: Product,
    val companyName: String?,
    /** Foto do modelo; nulo sem foto. Ilustrativa: não entra na prova. */
    val photoId: String?,
    val report: VerificationReport,
    val events: List<TimelineEvent>,
    val chainId: Long?,
    /** Nulo: o servidor não conseguiu consultar. */
    val ownership: Ownership? = null,
)

/** Evento criado sem rede, esperando o WorkManager enviar. [rejection] preenchido = o servidor recusou. */
data class PendingEvent(
    val clientEventId: String,
    val productId: String,
    val status: String,
    val location: String?,
    val description: String?,
    val latitude: Double?,
    val longitude: Double?,
    val accuracyMeters: Double?,
    val recordedAt: String,
    val rejection: String?,
)

data class NewEvent(
    val productId: String,
    val status: String,
    val location: String,
    val description: String,
    val latitude: Double?,
    val longitude: Double?,
    val accuracyMeters: Double?,
)

/** Retrato da integração com a blockchain, como o servidor o vê agora. */
data class BlockchainStatus(
    val enabled: Boolean,
    /** A rede respondeu. Falso é o cenário "blockchain fora do ar": o app continua operando e as provas ficam pendentes. */
    val reachable: Boolean,
    val contractVerified: Boolean,
    val currentBlock: Long?,
    val totalProofs: Long,
    val registeredProofs: Long,
    val pendingProofs: Long,
    val registrationFailures: Long,
    /** Rede das provas; nulo com a blockchain desligada (ou num servidor que ainda não a informa). */
    val chainId: Long? = null,
)
