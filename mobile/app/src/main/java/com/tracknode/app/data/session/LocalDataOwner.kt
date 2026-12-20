package com.tracknode.app.data.session

import android.content.Context

/** Guarda só o id do usuário dono do cache e da fila do aparelho (não é segredo: nunca token). */
interface LocalDataOwnerStore {
    fun read(): String?
    fun write(userId: String?)
}

/**
 * Cache e fila offline pertencem a quem os criou. Quando a sessão expira (ou não decifra) o app
 * volta ao login sem apagar nada, para o mesmo usuário reenviar a fila depois. Se outra pessoa
 * entrar, os dados do anterior são apagados antes de a sessão nova existir: senão a fila sairia
 * com o token dela e os eventos ficariam no nome (e na prova on-chain) do usuário errado.
 *
 * Dono desconhecido (instalação anterior a esta regra) conta como outro usuário: perde-se no máximo
 * cache e uma fila órfã, nunca se atribui evento a quem não o criou.
 *
 * Antes de apagar, o login pergunta [pendingFromOthers]: com eventos de outra conta ainda na fila, a
 * pessoa é avisada e só entra (apagando-os) se confirmar. Assim a fila de uma conta desativada, que
 * não consegue mais enviá-la, não some sem ninguém saber.
 */
class LocalDataGuard(
    private val owner: LocalDataOwnerStore,
    private val queuedEvents: suspend () -> Int = { 0 },
    private val wipe: suspend () -> Unit,
) {
    /** Quantos eventos na fila do aparelho [claim] apagaria se [userId] entrasse agora (0 se o dono é ele). */
    suspend fun pendingFromOthers(userId: String): Int = if (owner.read() == userId) 0 else queuedEvents()

    suspend fun claim(userId: String) {
        if (owner.read() != userId) wipe()
        owner.write(userId)
    }

    /** Depois do logout manual os dados já foram apagados: o aparelho fica sem dono. */
    fun release() = owner.write(null)
}

class SharedPrefsLocalDataOwnerStore(context: Context) : LocalDataOwnerStore {
    private val prefs = context.getSharedPreferences("tracknode_local_data", Context.MODE_PRIVATE)

    override fun read(): String? = prefs.getString(KEY, null)

    override fun write(userId: String?) {
        prefs.edit().apply { if (userId == null) remove(KEY) else putString(KEY, userId) }.commit()
    }

    private companion object {
        const val KEY = "owner_user_id"
    }
}
