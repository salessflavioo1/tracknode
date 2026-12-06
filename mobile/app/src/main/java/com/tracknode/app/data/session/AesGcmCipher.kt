package com.tracknode.app.data.session

import java.security.GeneralSecurityException
import javax.crypto.Cipher
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/** Cifra autenticada: qualquer byte alterado no disco faz a leitura falhar em vez de devolver lixo. */
interface SecretBox {
    fun seal(plain: ByteArray): ByteArray

    /** Nulo se o dado foi adulterado, truncado ou cifrado com outra chave. */
    fun open(sealed: ByteArray): ByteArray?
}

/** AES-256-GCM com IV aleatório de 12 bytes na frente do texto cifrado. A chave vem de [key] (Keystore em produção). */
class AesGcmBox(private val key: () -> SecretKey) : SecretBox {
    override fun seal(plain: ByteArray): ByteArray {
        // O IV é gerado pelo PROVEDOR: chaves do Android Keystore recusam IV escolhido por quem chama
        // ("Caller-provided IV not permitted"), e deixar o provedor escolher é o que garante um IV novo a cada cifragem.
        val cipher = Cipher.getInstance(TRANSFORM).apply { init(Cipher.ENCRYPT_MODE, key()) }
        val iv = cipher.iv
        check(iv.size == IV_BYTES) { "IV inesperado: ${iv.size} bytes" }
        return iv + cipher.doFinal(plain)
    }

    override fun open(sealed: ByteArray): ByteArray? {
        if (sealed.size < IV_BYTES + TAG_BITS / 8) return null
        return try {
            val cipher = Cipher.getInstance(TRANSFORM).apply {
                init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(TAG_BITS, sealed.copyOfRange(0, IV_BYTES)))
            }
            cipher.doFinal(sealed, IV_BYTES, sealed.size - IV_BYTES)
        } catch (_: GeneralSecurityException) {
            null
        }
    }

    private companion object {
        const val TRANSFORM = "AES/GCM/NoPadding"
        const val IV_BYTES = 12
        const val TAG_BITS = 128
    }
}
