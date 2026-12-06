package com.tracknode.app.data

import com.tracknode.app.data.session.AesGcmBox
import com.tracknode.app.data.session.SessionCodec
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.User
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test
import javax.crypto.KeyGenerator

class SessionStorageTest {
    private val session = StoredSession("acc-123", 1_800_000_000_000, "ref-456", User("u1", "op@tracknode.example", Role.OPERATOR, true))
    private fun newKey() = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()

    @Test
    fun `codec faz a viagem de ida e volta`() {
        assertEquals(session, SessionCodec.decode(SessionCodec.encode(session)))
    }

    @Test
    fun `dado corrompido ou de perfil desconhecido vira sem sessao, nao excecao`() {
        assertNull(SessionCodec.decode("lixo".toByteArray()))
        assertNull(SessionCodec.decode(ByteArray(0)))
        val unknownRole = String(SessionCodec.encode(session)).replace("OPERATOR", "ROOT").toByteArray()
        assertNull("perfil desconhecido não vira um perfil qualquer", SessionCodec.decode(unknownRole))
    }

    @Test
    fun `cifra e decifra e o texto cifrado nao contem o token`() {
        val key = newKey()
        val box = AesGcmBox { key }
        val plain = SessionCodec.encode(session)

        val sealed = box.seal(plain)

        assertArrayEquals(plain, box.open(sealed))
        assertFalse("o token não pode aparecer em claro no disco", String(sealed, Charsets.ISO_8859_1).contains("ref-456"))
    }

    @Test
    fun `cada cifragem usa um IV novo`() {
        val box = AesGcmBox(newKey().let { k -> { k } })
        val plain = "mesmo texto".toByteArray()
        assertFalse(box.seal(plain).contentEquals(box.seal(plain)))
    }

    @Test
    fun `qualquer byte alterado faz a leitura falhar`() {
        val key = newKey()
        val box = AesGcmBox { key }
        val sealed = box.seal(SessionCodec.encode(session))
        for (i in listOf(0, 11, 12, sealed.size / 2, sealed.size - 1)) {
            val tampered = sealed.copyOf().also { it[i] = (it[i].toInt() xor 0x01).toByte() }
            assertNull("byte $i alterado deveria ser recusado", box.open(tampered))
        }
    }

    @Test
    fun `chave errada, dado truncado ou vazio nao decifram`() {
        val sealed = AesGcmBox { newKey() }.seal(SessionCodec.encode(session))
        val other = AesGcmBox { newKey() }
        assertNull(other.open(sealed))
        val box = AesGcmBox(newKey().let { k -> { k } })
        assertNull(box.open(box.seal("x".toByteArray()).copyOf(10)))
        assertNull(box.open(ByteArray(0)))
        assertNotNull(box.open(box.seal(ByteArray(0)))) // texto vazio é válido, só mais curto que o mínimo
    }
}
