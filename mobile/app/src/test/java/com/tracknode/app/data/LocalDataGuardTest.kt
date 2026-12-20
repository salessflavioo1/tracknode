package com.tracknode.app.data

import com.tracknode.app.data.session.LocalDataGuard
import com.tracknode.app.data.session.LocalDataOwnerStore
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class LocalDataGuardTest {
    private class MemoryOwner(var value: String? = null) : LocalDataOwnerStore {
        override fun read() = value
        override fun write(userId: String?) {
            value = userId
        }
    }

    private var wipes = 0
    private fun guard(owner: MemoryOwner) = LocalDataGuard(owner) { wipes++ }

    @Test
    fun `o mesmo usuario voltando apos a sessao expirar mantem a fila`() = runBlocking {
        val owner = MemoryOwner("u1")

        guard(owner).claim("u1")

        assertEquals(0, wipes)
        assertEquals("u1", owner.value)
    }

    @Test
    fun `outro usuario entrando apaga cache e fila do anterior`() = runBlocking {
        val owner = MemoryOwner("u1")

        guard(owner).claim("u2")

        assertEquals(1, wipes)
        assertEquals("u2", owner.value)
    }

    @Test
    fun `dono desconhecido conta como outro usuario`() = runBlocking {
        val owner = MemoryOwner(null)

        guard(owner).claim("u1")

        assertEquals("nunca se atribui evento a quem não o criou", 1, wipes)
        assertEquals("u1", owner.value)
    }

    @Test
    fun `fila de outra conta e contada antes de apagar, a do proprio dono nao`() = runBlocking {
        val owner = MemoryOwner("u1")
        val g = LocalDataGuard(owner, queuedEvents = { 3 }) { wipes++ }

        assertEquals("a fila é do próprio usuário: nada a avisar", 0, g.pendingFromOthers("u1"))
        assertEquals(3, g.pendingFromOthers("u2"))
        assertEquals("perguntar não apaga nada", 0, wipes)
        assertEquals("u1", owner.value)
    }

    @Test
    fun `dono desconhecido com fila tambem e avisado`() = runBlocking {
        val g = LocalDataGuard(MemoryOwner(null), queuedEvents = { 2 }) { wipes++ }

        assertEquals(2, g.pendingFromOthers("u1"))
    }

    @Test
    fun `logout deixa o aparelho sem dono`() {
        val owner = MemoryOwner("u1")

        guard(owner).release()

        assertNull(owner.value)
    }
}
