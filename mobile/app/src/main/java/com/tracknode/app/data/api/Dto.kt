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
