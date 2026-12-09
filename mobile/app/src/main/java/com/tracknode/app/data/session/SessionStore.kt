package com.tracknode.app.data.session

import com.tracknode.app.domain.User
import kotlinx.coroutines.flow.Flow

data class StoredSession(
    val accessToken: String,
    val accessExpiresAtMs: Long,
    val refreshToken: String,
    val user: User,
)

/** Onde a sessão vive. Em produção é cifrada com o Android Keystore; nos testes, em memória. */
interface SessionStore {
    val session: Flow<StoredSession?>
    suspend fun read(): StoredSession?
    suspend fun write(session: StoredSession)
    suspend fun clear()
}
