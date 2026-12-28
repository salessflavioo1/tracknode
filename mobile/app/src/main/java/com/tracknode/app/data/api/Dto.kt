package com.tracknode.app.data.api

import kotlinx.serialization.Serializable

@Serializable
data class LoginRequest(val email: String, val password: String)

@Serializable
data class RefreshRequest(val refreshToken: String)

@Serializable
data class UserDto(val id: String, val email: String, val role: String, val active: Boolean)

@Serializable
data class SessionDto(
    val accessToken: String,
    val accessExpiresAt: String,
    val refreshToken: String,
    val refreshExpiresAt: String,
    val user: UserDto,
)

@Serializable
data class ProductDto(
    val id: String,
    val name: String,
    val sku: String,
    val origin: String? = null,
    val lotCode: String? = null,
    val description: String? = null,
    val currentStatus: String,
    // Nulos no produto avulso; ausentes num servidor anterior aos itens numerados.
    val collection: String? = null,
    val serialNumber: Int? = null,
    val editionSize: Int? = null,
    val attributes: List<AttributeDto> = emptyList(),
    /** Só vem na lista. */
    val lastEvent: LastEventDto? = null,
)

@Serializable
data class AttributeDto(val name: String, val value: String)

@Serializable
data class LastEventDto(val status: String)

@Serializable
data class StepDto(val status: String, val label: String)

@Serializable
data class CompanyDto(
    val itemLabel: String,
    val itemLabelPlural: String? = null,
    val steps: List<StepDto> = emptyList(),
)

@Serializable
data class CreateProductRequest(
    val name: String,
    val sku: String,
    val origin: String? = null,
    val lotCode: String? = null,
    val description: String? = null,
)

@Serializable
data class EventDto(
    val id: String,
    val productId: String,
    val status: String,
    val stage: String,
    val location: String? = null,
    val description: String? = null,
    val timestamp: String,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val accuracyMeters: Double? = null,
    val clientEventId: String,
    val recordedAt: String,
    val transactionHash: String? = null,
    val onChainTxHash: String? = null,
)

@Serializable
data class CreateEventRequest(
    val status: String,
    val location: String? = null,
    val description: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val accuracyMeters: Double? = null,
    val clientEventId: String,
    val recordedAt: String,
)

@Serializable
data class VerificationEventDto(
    val id: String,
    val seal: String,
    val onChainChecked: Boolean = false,
)

@Serializable
data class VerificationDto(
    val seal: String,
    val checkedAt: String,
    val events: List<VerificationEventDto>,
)

@Serializable
data class CreateUserRequest(val email: String, val password: String, val role: String)

@Serializable
data class UpdateUserRequest(val role: String? = null, val active: Boolean? = null, val password: String? = null)

@Serializable
data class ErrorEnvelope(val error: ErrorBody? = null)

@Serializable
data class ErrorBody(val code: String? = null, val message: String? = null)


@Serializable
data class BlockchainStatusDto(
    val enabled: Boolean,
    val reachable: Boolean = false,
    val contractVerified: Boolean = false,
    val currentBlock: Long? = null,
    val totalProofs: Long = 0,
    val registeredProofs: Long = 0,
    val pendingProofs: Long = 0,
    val registrationFailures: Long = 0,
    val chainId: Long? = null,
)

/** Relatório da verificação pública, com tudo o que a tela de quem não tem conta mostra. */
@Serializable
data class PublicItemDto(
    val product: PublicProductDto,
    val seal: String,
    val checkedAt: String,
    val chainId: Long? = null,
    val events: List<PublicEventDto>,
)

@Serializable
data class PublicProductDto(
    val id: String,
    val name: String,
    val sku: String,
    val origin: String? = null,
    val lotCode: String? = null,
    val description: String? = null,
    val status: String,
    val collection: String? = null,
    val serialNumber: Int? = null,
    val editionSize: Int? = null,
    val attributes: List<AttributeDto> = emptyList(),
    val companyName: String? = null,
    val photoUrl: String? = null,
    val ownership: OwnershipDto? = null,
)

@Serializable
data class OwnershipDto(val hasOwner: Boolean, val notice: String? = null, val noticeAt: String? = null)

@Serializable
data class OwnedItemDto(
    val productId: String,
    val name: String,
    val sku: String,
    val status: String,
    val collection: String? = null,
    val companyName: String? = null,
    val photoUrl: String? = null,
    val serialNumber: Int? = null,
    val editionSize: Int? = null,
    // Ausentes na prévia do convite, que mostra só o item.
    val since: String = "",
    val notice: String? = null,
    val noticeAt: String? = null,
    val transferExpiresAt: String? = null,
)

@Serializable
data class EmailRequest(val email: String)

@Serializable
data class ConfirmSignupRequest(val email: String, val code: String, val password: String, val acceptedPrivacy: Boolean)

@Serializable
data class ConfirmResetRequest(val email: String, val code: String, val password: String)

@Serializable
data class ChangePasswordRequest(val currentPassword: String, val newPassword: String)

@Serializable
data class PasswordRequest(val password: String)

@Serializable
data class ClaimRequest(val productId: String, val secretCode: String)

@Serializable
data class CodeRequest(val code: String)

@Serializable
data class NoticeRequest(val notice: String)

@Serializable
data class InviteDto(val code: String, val expiresAt: String)

@Serializable
data class PublicEventDto(
    val id: String,
    val status: String,
    val stage: String,
    val location: String? = null,
    val description: String? = null,
    val timestamp: String,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val proofHash: String,
    val onChainTxHash: String? = null,
    val seal: String,
    val onChainChecked: Boolean = false,
)
