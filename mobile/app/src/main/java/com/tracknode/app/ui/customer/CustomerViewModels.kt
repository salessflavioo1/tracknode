package com.tracknode.app.ui.customer

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tracknode.app.AppDeps
import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.domain.ItemCard
import com.tracknode.app.domain.OwnedItem
import com.tracknode.app.domain.OwnerNotice
import com.tracknode.app.domain.PublicItem
import com.tracknode.app.domain.SECRET_CODE_LENGTH
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.TransferInvite
import com.tracknode.app.domain.cleanSecretCode
import com.tracknode.app.ui.UsersState.Companion.MIN_PASSWORD
import com.tracknode.app.ui.toCodeRequestMessage
import com.tracknode.app.ui.toMessage
import com.tracknode.app.domain.proofRefreshDelayMs
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

const val EMAIL_CODE_LENGTH = 6

private fun ApiError.status(): Int? = (this as? ApiError.Http)?.status

/** Conta pronta, mas a sessão não abriu porque a fila de outra conta seria apagada: quem decide é a tela de entrar, que pergunta. */
private fun ApiError.toAccountMessage(): String =
    if (this is ApiError.OtherUserQueue) "Tudo certo com a sua conta. Este aparelho tem registros de outra conta ainda não enviados: volte e toque em Entrar para continuar." else toMessage()

// ---------------- criar conta e senha nova ----------------

data class SignupState(
    val email: String = "", val password: String = "", val accepted: Boolean = false,
    /** Falso: formulário. Verdadeiro: esperando o código do e-mail. */
    val confirming: Boolean = false,
    val code: String = "", val busy: Boolean = false, val error: String? = null, val notice: String? = null,
) {
    val canRequest: Boolean get() = '@' in email && password.length >= MIN_PASSWORD && accepted && !busy
    val canConfirm: Boolean get() = code.length == EMAIL_CODE_LENGTH && !busy
}

/** Sucesso não vira estado: a sessão aberta troca a tela sozinha. */
class SignupViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(SignupState())
    val state: StateFlow<SignupState> = _state

    fun edit(change: (SignupState) -> SignupState) = _state.update { change(it).copy(error = null, notice = null) }
    fun onCode(v: String) = edit { it.copy(code = v.filter(Char::isDigit).take(EMAIL_CODE_LENGTH)) }

    fun requestCode() {
        val s = _state.value
        if (s.canRequest) send(s.email.trim(), again = false)
    }

    fun resend() {
        val s = _state.value
        if (!s.busy) send(s.email.trim(), again = true)
    }

    private fun send(email: String, again: Boolean) {
        _state.update { it.copy(busy = true, error = null, notice = null) }
        viewModelScope.launch {
            when (val res = c.sessions.requestSignup(email)) {
                is ApiResult.Ok -> _state.update { it.copy(busy = false, email = email, confirming = true, code = "", notice = if (again) "Enviamos outro código. O anterior não vale mais." else null) }
                is ApiResult.Failure -> _state.update { it.copy(busy = false, error = res.error.toCodeRequestMessage()) }
            }
        }
    }

    fun confirm() {
        val s = _state.value
        if (!s.canConfirm) return
        _state.update { it.copy(busy = true, error = null, notice = null) }
        viewModelScope.launch {
            val res = c.sessions.confirmSignup(s.email, s.code, s.password)
            if (res is ApiResult.Failure) _state.update { it.copy(busy = false, code = "", error = res.error.toAccountMessage()) }
        }
    }

    /** Volta ao formulário para corrigir o e-mail. */
    fun back() = edit { it.copy(confirming = false, code = "") }
}

data class ResetState(val code: String = "", val password: String = "", val busy: Boolean = false, val error: String? = null, val notice: String? = null) {
    val canSubmit: Boolean get() = code.length == EMAIL_CODE_LENGTH && password.length >= MIN_PASSWORD && !busy
}

class ResetPasswordViewModel(private val c: AppDeps, private val email: String) : ViewModel() {
    private val _state = MutableStateFlow(ResetState())
    val state: StateFlow<ResetState> = _state

    fun onCode(v: String) = _state.update { it.copy(code = v.filter(Char::isDigit).take(EMAIL_CODE_LENGTH), error = null) }
    fun onPassword(v: String) = _state.update { it.copy(password = v, error = null) }

    fun resend() {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, error = null, notice = null) }
        viewModelScope.launch {
            val res = c.sessions.requestPasswordReset(email)
            _state.update {
                if (res is ApiResult.Failure) it.copy(busy = false, error = res.error.toCodeRequestMessage())
                else it.copy(busy = false, code = "", notice = "Enviamos outro código. O anterior não vale mais.")
            }
        }
    }

    fun submit() {
        val s = _state.value
        if (!s.canSubmit) return
        _state.update { it.copy(busy = true, error = null, notice = null) }
        viewModelScope.launch {
            val res = c.sessions.confirmPasswordReset(email, s.code, s.password)
            if (res is ApiResult.Failure) _state.update { it.copy(busy = false, error = res.error.toAccountMessage()) }
        }
    }
}

// ---------------- meus itens ----------------

sealed interface Load<out T> {
    data object Loading : Load<Nothing>
    data class Ready<T>(val value: T) : Load<T>
    data class Failed(val message: String) : Load<Nothing>
}

class MyItemsViewModel(private val c: AppDeps) : ViewModel() {
    private val _items = MutableStateFlow<Load<List<OwnedItem>>>(Load.Loading)
    val items: StateFlow<Load<List<OwnedItem>>> = _items
    private val _stale = MutableStateFlow<String?>(null)

    /** A atualização falhou e a lista na tela é a de antes. */
    val stale: StateFlow<String?> = _stale

    fun refresh() {
        viewModelScope.launch {
            when (val res = c.api.myItems()) {
                is ApiResult.Ok -> {
                    _items.value = Load.Ready(res.value)
                    _stale.value = null
                }
                is ApiResult.Failure -> if (_items.value is Load.Ready) _stale.value = res.error.toMessage() else _items.value = Load.Failed(res.error.toMessage())
            }
        }
    }
}

/** [report] nulo: a verificação não respondeu, e sem ela não há veredito. */
data class MyItem(val owned: OwnedItem, val report: PublicItem?)

/**
 * O item e as ações do dono. Cada ação avisa quem chamou só depois de o servidor confirmar.
 * [gone]: o item deixou de ser desta conta (o convite foi aceito, ou ele foi devolvido em outro aparelho).
 */
class MyItemViewModel(private val c: AppDeps, private val id: String) : ViewModel() {
    private val _state = MutableStateFlow<Load<MyItem>>(Load.Loading)
    val state: StateFlow<Load<MyItem>> = _state
    private val _gone = MutableStateFlow(false)
    val gone: StateFlow<Boolean> = _gone
    private val _busy = MutableStateFlow(false)
    val busy: StateFlow<Boolean> = _busy
    private val _error = MutableStateFlow<String?>(null)
    val error: StateFlow<String?> = _error

    fun refresh() {
        viewModelScope.launch {
            val report = async { c.api.publicItem(id) }
            when (val owned = c.api.myItem(id)) {
                is ApiResult.Ok -> {
                    val before = (_state.value as? Load.Ready)?.value?.report
                    _state.value = Load.Ready(MyItem(owned.value, (report.await() as? ApiResult.Ok)?.value ?: before))
                }
                is ApiResult.Failure -> when {
                    owned.error.status() == 404 -> _gone.value = true
                    _state.value is Load.Ready -> _error.value = owned.error.toMessage()
                    else -> _state.value = Load.Failed(owned.error.toMessage())
                }
            }
        }
    }

    /** Prova ainda sem registro na blockchain: consulta de novo, com esperas crescentes. A tela chama só enquanto está visível. */
    suspend fun watchPendingProof() {
        _state.map { (it as? Load.Ready)?.value?.report?.report?.seal == Seal.PENDING }.distinctUntilChanged().collectLatest { pending ->
            var attempt = 0
            while (pending) {
                delay(proofRefreshDelayMs(attempt++) ?: return@collectLatest)
                refresh()
            }
        }
    }

    fun publish(notice: OwnerNotice, done: () -> Unit) = act(done) { c.api.setNotice(id, notice) }
    fun clearNotice() = act(::refresh) { c.api.clearNotice(id) }
    fun release(done: () -> Unit) = act(done) { c.api.release(id) }

    private fun act(done: () -> Unit, call: suspend () -> ApiResult<Unit>) {
        if (_busy.value) return
        _busy.value = true
        _error.value = null
        viewModelScope.launch {
            val res = call()
            _busy.value = false
            when {
                res is ApiResult.Ok -> done()
                res is ApiResult.Failure && res.error.status() == 404 -> _gone.value = true
                res is ApiResult.Failure -> _error.value = res.error.toMessage()
            }
        }
    }
}

// ---------------- código secreto ----------------

data class CodeState(val code: String = "", val busy: Boolean = false, val error: String? = null) {
    val complete: Boolean get() = code.length == SECRET_CODE_LENGTH && !busy
}

class ClaimViewModel(private val c: AppDeps, private val productId: String) : ViewModel() {
    private val _state = MutableStateFlow(CodeState())
    val state: StateFlow<CodeState> = _state
    private val _item = MutableStateFlow<ItemCard?>(null)
    val item: StateFlow<ItemCard?> = _item

    init {
        viewModelScope.launch {
            (c.api.publicItem(productId) as? ApiResult.Ok)?.let { _item.value = ItemCard(it.value.product, it.value.companyName, it.value.photoId) }
        }
    }

    fun onCode(v: String) = _state.update { it.copy(code = cleanSecretCode(v), error = null) }

    fun submit(done: () -> Unit) {
        val s = _state.value
        if (!s.complete) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.claim(productId, s.code)) {
                is ApiResult.Ok -> {
                    _state.value = CodeState()
                    done()
                }
                is ApiResult.Failure -> _state.update { it.copy(busy = false, error = res.error.toMessage()) }
            }
        }
    }
}

// ---------------- transferência ----------------

sealed interface InviteState {
    data object Loading : InviteState

    /** Já havia um convite: o código não aparece de novo, e criar outro anula o anterior. */
    data class AlreadyOpen(val expiresAt: String) : InviteState
    data class Open(val invite: TransferInvite) : InviteState
    data class Failed(val message: String) : InviteState
}

class InviteViewModel(private val c: AppDeps, private val productId: String) : ViewModel() {
    private val _state = MutableStateFlow<InviteState>(InviteState.Loading)
    val state: StateFlow<InviteState> = _state
    private val _item = MutableStateFlow<ItemCard?>(null)
    val item: StateFlow<ItemCard?> = _item
    private val _error = MutableStateFlow<String?>(null)
    val error: StateFlow<String?> = _error

    init {
        load()
    }

    fun load() {
        _state.value = InviteState.Loading
        viewModelScope.launch {
            when (val res = c.api.myItem(productId)) {
                is ApiResult.Failure -> _state.value = InviteState.Failed(res.error.toMessage())
                is ApiResult.Ok -> {
                    _item.value = res.value.item
                    val open = res.value.transferExpiresAt
                    if (open == null) create() else _state.value = InviteState.AlreadyOpen(open)
                }
            }
        }
    }

    fun replace() {
        if (_state.value is InviteState.Loading) return
        _state.value = InviteState.Loading
        viewModelScope.launch { create() }
    }

    private suspend fun create() {
        _state.value = when (val res = c.api.startTransfer(productId)) {
            is ApiResult.Ok -> InviteState.Open(res.value)
            is ApiResult.Failure -> InviteState.Failed(res.error.toMessage())
        }
    }

    fun cancel(done: () -> Unit) {
        _error.value = null
        viewModelScope.launch {
            when (val res = c.api.cancelTransfer(productId)) {
                is ApiResult.Ok -> done()
                is ApiResult.Failure -> _error.value = res.error.toMessage()
            }
        }
    }
}

/** [seal] nulo: a verificação não respondeu. */
data class Offer(val item: ItemCard, val seal: Seal?, val notice: OwnerNotice?)

data class ReceiveState(val code: String = "", val offer: Offer? = null, val busy: Boolean = false, val error: String? = null) {
    val complete: Boolean get() = code.length == SECRET_CODE_LENGTH && !busy
}

class ReceiveViewModel(private val c: AppDeps, scanned: String?) : ViewModel() {
    private val _state = MutableStateFlow(ReceiveState(code = scanned?.let(::cleanSecretCode).orEmpty()))
    val state: StateFlow<ReceiveState> = _state

    init {
        if (scanned != null) preview()
    }

    fun onCode(v: String) = _state.update { it.copy(code = cleanSecretCode(v), error = null) }

    fun preview() {
        val s = _state.value
        if (!s.complete) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.previewTransfer(s.code)) {
                is ApiResult.Failure -> _state.update { it.copy(busy = false, error = res.error.toMessage()) }
                is ApiResult.Ok -> {
                    val public = (c.api.publicItem(res.value.product.id) as? ApiResult.Ok)?.value
                    _state.update { it.copy(busy = false, offer = Offer(res.value, public?.report?.seal, public?.ownership?.notice)) }
                }
            }
        }
    }

    fun accept(done: (productId: String) -> Unit) {
        val s = _state.value
        if (s.offer == null || s.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.acceptTransfer(s.code)) {
                is ApiResult.Ok -> done(s.offer.item.product.id)
                // Se a resposta do primeiro toque se perdeu, o convite já foi usado, mas por esta conta.
                is ApiResult.Failure -> if (res.error.status() == 422 && c.api.myItem(s.offer.item.product.id) is ApiResult.Ok) done(s.offer.item.product.id) else _state.update { it.copy(busy = false, error = res.error.toMessage()) }
            }
        }
    }
}

// ---------------- conta ----------------

data class PasswordState(val current: String = "", val new: String = "", val busy: Boolean = false, val error: String? = null) {
    val canSubmit: Boolean get() = current.isNotEmpty() && new.length >= MIN_PASSWORD && !busy
}

class ChangePasswordViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(PasswordState())
    val state: StateFlow<PasswordState> = _state

    fun edit(change: (PasswordState) -> PasswordState) = _state.update { change(it).copy(error = null) }

    fun submit(done: () -> Unit) {
        val s = _state.value
        if (!s.canSubmit) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.changePassword(s.current, s.new)) {
                is ApiResult.Ok -> done()
                is ApiResult.Failure -> _state.update { it.copy(busy = false, current = "", error = res.error.toMessage()) }
            }
        }
    }
}

/** [items] nulo: ainda não se sabe quantos itens ficarão sem dono. */
data class DeleteState(val password: String = "", val items: Int? = null, val busy: Boolean = false, val error: String? = null) {
    val canSubmit: Boolean get() = password.isNotEmpty() && !busy
}

class DeleteAccountViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(DeleteState())
    val state: StateFlow<DeleteState> = _state

    init {
        viewModelScope.launch { (c.api.myItems() as? ApiResult.Ok)?.let { r -> _state.update { it.copy(items = r.value.size) } } }
    }

    fun onPassword(v: String) = _state.update { it.copy(password = v, error = null) }

    fun submit() {
        val s = _state.value
        if (!s.canSubmit) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.deleteAccount(s.password)) {
                is ApiResult.Ok -> c.logout() // a conta já não existe: limpa o aparelho e volta à abertura
                is ApiResult.Failure -> _state.update { it.copy(busy = false, password = "", error = res.error.toMessage()) }
            }
        }
    }
}
