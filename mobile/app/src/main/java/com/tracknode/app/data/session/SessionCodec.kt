package com.tracknode.app.data.session

import com.tracknode.app.domain.Role
import com.tracknode.app.domain.User
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

@Serializable
private data class StoredJson(
    val accessToken: String,
    val accessExpiresAtMs: Long,
    val refreshToken: String,
    val userId: String,
    val email: String,
    val role: String,
    val active: Boolean,
)

/** Converte a sessão de/para bytes (JSON). Nunca é gravado sem passar pela cifra. */
object SessionCodec {
    private val json = Json { ignoreUnknownKeys = true }

    fun encode(s: StoredSession): ByteArray = json.encodeToString(
        StoredJson.serializer(),
        StoredJson(s.accessToken, s.accessExpiresAtMs, s.refreshToken, s.user.id, s.user.email, s.user.role.name, s.user.active),
    ).toByteArray(Charsets.UTF_8)

    /** Dado corrompido ou de versão incompatível vira "sem sessão" (novo login), nunca uma exceção na abertura do app. */
    fun decode(bytes: ByteArray): StoredSession? = runCatching {
        val j = json.decodeFromString(StoredJson.serializer(), bytes.toString(Charsets.UTF_8))
        val role = Role.entries.firstOrNull { it.name == j.role } ?: return null
        StoredSession(j.accessToken, j.accessExpiresAtMs, j.refreshToken, User(j.userId, j.email, role, j.active))
    }.getOrNull()
}
