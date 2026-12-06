package com.tracknode.app.data.session

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import java.security.KeyStore
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey

private val Context.sessionDataStore by preferencesDataStore(name = "session")

/** Tokens guardados cifrados com uma chave do Android Keystore (não exportável): nunca em texto puro no disco. */
class KeystoreSessionStore(
    private val context: Context,
    private val box: SecretBox = AesGcmBox(::keystoreKey),
) : SessionStore {

    private val slot = stringPreferencesKey("session_v1")

    override val session: Flow<StoredSession?> = context.sessionDataStore.data.map { it[slot]?.let(::decrypt) }

    override suspend fun read(): StoredSession? = session.first()

    override suspend fun write(session: StoredSession) {
        val sealed = box.seal(SessionCodec.encode(session))
        context.sessionDataStore.edit { it[slot] = Base64.encodeToString(sealed, Base64.NO_WRAP) }
    }

    override suspend fun clear() {
        context.sessionDataStore.edit { it.remove(slot) }
    }

    private fun decrypt(encoded: String): StoredSession? {
        val bytes = runCatching { Base64.decode(encoded, Base64.NO_WRAP) }.getOrNull() ?: return null
        return box.open(bytes)?.let(SessionCodec::decode)
    }

    private companion object {
        const val ANDROID_KEYSTORE = "AndroidKeyStore"
        const val ALIAS = "tracknode_session_key"
    }
}

private fun keystoreKey(): SecretKey {
    val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
    (ks.getKey("tracknode_session_key", null) as? SecretKey)?.let { return it }
    val spec = KeyGenParameterSpec.Builder("tracknode_session_key", KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
        .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
        .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
        .setKeySize(256)
        .build()
    return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply { init(spec) }.generateKey()
}
