package com.tracknode.app.data

import com.tracknode.app.data.session.SessionStore
import com.tracknode.app.data.session.StoredSession
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow

class InMemorySessionStore(initial: StoredSession? = null) : SessionStore {
    private val state = MutableStateFlow(initial)
    override val session: Flow<StoredSession?> = state
    override suspend fun read(): StoredSession? = state.value
    override suspend fun write(session: StoredSession) {
        state.value = session
    }

    override suspend fun clear() {
        state.value = null
    }
}
