package com.tracknode.app.ui

import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import com.tracknode.app.AppContainer
import com.tracknode.app.AppDeps
import com.tracknode.app.TrackNodeApp
import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.CreateUserRequest
import com.tracknode.app.data.api.UpdateUserRequest
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.repo.ProductDetail
import com.tracknode.app.data.repo.RegisterResult
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.NewEvent
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.productPublicUrl
import com.tracknode.app.domain.PublicItem
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.ScannedCode
import com.tracknode.app.domain.User
import com.tracknode.app.domain.VerificationReport
import com.tracknode.app.domain.parseScannedCode
import com.tracknode.app.domain.ignoreSilentRefresh
import com.tracknode.app.domain.pendingProofIds
import com.tracknode.app.domain.pendingQueueKey
import com.tracknode.app.domain.verificationCoversTimeline
import com.tracknode.app.domain.proofRefreshDelayMs
import com.tracknode.app.domain.timelineFingerprint
import com.tracknode.app.domain.search
import com.tracknode.app.domain.shortTitle
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

@Composable
fun appContainer(): AppContainer = (LocalContext.current.applicationContext as TrackNodeApp).container

/** Nomes de itens e etapas da empresa de quem entrou. */
@Composable
fun currentCompany(): Company = appContainer().company.company.collectAsStateWithLifecycle().value

@Composable
inline fun <reified VM : ViewModel> containerViewModel(crossinline create: (AppContainer) -> VM): VM {
    val container = appContainer()
    return viewModel(factory = object : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = create(container) as T
    })
}

// ---------------- login ----------------

/** [othersQueued]: eventos de outra conta na fila que este login apagaria; não nulo = o aviso está aberto. */
data class LoginState(
    val email: String = "",
    val password: String = "",
    val loading: Boolean = false,
    val error: String? = null,
    val othersQueued: Int? = null,
) {
    val canSubmit: Boolean get() = email.isNotBlank() && password.isNotEmpty() && !loading
}

class LoginViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(LoginState())
    val state: StateFlow<LoginState> = _state
    val sessionExpired: StateFlow<Boolean> = c.sessions.expired

    /** Pede o código da senha nova para o e-mail já digitado. */
    fun forgotPassword(onSent: (email: String) -> Unit) {
        val email = _state.value.email.trim()
        if (_state.value.loading) return
        if ('@' !in email) {
            _state.update { it.copy(error = "Digite o seu e-mail acima para receber o código.") }
            return
        }
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            val res = c.sessions.requestPasswordReset(email)
            _state.update { it.copy(loading = false, error = (res as? ApiResult.Failure)?.error?.toCodeRequestMessage()) }
            if (res is ApiResult.Ok) onSent(email)
        }
    }

    fun onEmail(v: String) = _state.update { it.copy(email = v, error = null) }
    fun onPassword(v: String) = _state.update { it.copy(password = v, error = null) }

    fun submit() = login(discardOthersQueue = false)

    /** A pessoa leu o aviso e aceitou apagar os eventos da outra conta para entrar. */
    fun confirmDiscardOthersQueue() = login(discardOthersQueue = true)

    /** Fechou o aviso: não entra e a fila da outra conta fica como está. */
    fun keepOthersQueue() = _state.update { it.copy(othersQueued = null, password = "") }

    private fun login(discardOthersQueue: Boolean) {
        val s = _state.value
        if (!s.canSubmit) return
        _state.update { it.copy(loading = true, error = null, othersQueued = null) }
        viewModelScope.launch {
            when (val res = c.sessions.login(s.email.trim(), s.password, discardOthersQueue)) {
                is ApiResult.Ok -> {
                    c.outboxScheduler.retryNow() // o que ficou na fila antes sai agora
                    _state.value = LoginState()
                }
                is ApiResult.Failure -> {
                    val others = (res.error as? ApiError.OtherUserQueue)?.pending
                    // A senha fica só enquanto o aviso está aberto (para entrar ao confirmar); falha de verdade a apaga.
                    if (others != null) {
                        _state.update { it.copy(loading = false, othersQueued = others) }
                    } else {
                        _state.update { it.copy(loading = false, password = "", error = res.error.toMessage()) }
                    }
                }
            }
        }
    }
}

// ---------------- home ----------------

sealed interface ChainState {
    data object Loading : ChainState
    data class Loaded(val status: com.tracknode.app.domain.BlockchainStatus) : ChainState
    data class Failed(val message: String) : ChainState
}

data class HomeState(val pendingEvents: Int = 0, val chain: ChainState = ChainState.Loading)

class HomeViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(HomeState())
    val state: StateFlow<HomeState> = _state

    fun refresh() {
        viewModelScope.launch {
            // A fila vem do aparelho e aparece na hora; o status vem do servidor e pode demorar ou falhar.
            _state.update { it.copy(pendingEvents = c.outboxDao.countSendable(), chain = ChainState.Loading) }
            val chain = when (val res = c.api.blockchainStatus()) {
                is ApiResult.Ok -> ChainState.Loaded(res.value)
                is ApiResult.Failure -> ChainState.Failed(res.error.toMessage())
            }
            _state.update { it.copy(chain = chain) }
        }
    }

    fun syncNow() {
        c.outboxScheduler.retryNow()
    }
}

// ---------------- produtos ----------------

sealed interface ListState {
    data object Loading : ListState
    data class Loaded(val items: List<Product>, val offline: Boolean) : ListState
    data class Failed(val message: String) : ListState
}

/** Registro deste aparelho que ainda não chegou ao servidor ([rejected] = foi recusado e não será reenviado). */
data class QueueMark(val status: String, val rejected: Boolean)

/** Modo de vários itens. Os escaneados entram no topo, para a pessoa conferir o que acabou de ler. */
data class Selection(val items: List<Product> = emptyList(), val scanning: Boolean = false, val notice: String? = null) {
    val ids: Set<String> = items.mapTo(hashSetOf()) { it.id }
}

class ProductsViewModel(private val c: AppDeps, private val searchOn: CoroutineDispatcher = Dispatchers.Default) : ViewModel() {
    private val _state = MutableStateFlow<ListState>(ListState.Loading)
    val state: StateFlow<ListState> = _state
    private val _query = MutableStateFlow("")
    val query: StateFlow<String> = _query
    private val _selection = MutableStateFlow<Selection?>(null)
    val selection: StateFlow<Selection?> = _selection
    private var lastRaw: String? = null
    private var lastSeenMs = 0L
    private var loading: Job? = null

    val canWrite: StateFlow<Boolean> = c.sessionStore.session.map { it?.user?.role?.canWrite == true }
        .stateIn(viewModelScope, SharingStarted.Eagerly, false)

    /** O que a busca encontra na lista carregada. Fora da thread da tela: a lista pode ter milhares de itens. */
    val found: StateFlow<List<Product>> = combine(_state, _query) { s, q -> (s as? ListState.Loaded)?.items.orEmpty().search(q) }
        .flowOn(searchOn).stateIn(viewModelScope, SharingStarted.Eagerly, emptyList())

    /** Por item, o registro mais recente que está na fila deste aparelho. */
    val queue: StateFlow<Map<String, QueueMark>> = c.outboxDao.observeAll()
        .map { q -> q.associate { it.productId to QueueMark(it.status, it.rejection != null) } }
        .stateIn(viewModelScope, SharingStarted.Eagerly, emptyMap())

    init {
        load()
        viewModelScope.launch {
            c.events.registrations.drop(1).collect { _selection.value = null } // registrou: a seleção cumpriu o papel dela
        }
        viewModelScope.launch {
            // Registro novo ou fila que andou muda a etapa dos itens. Enquanto a fila escoa a espera é maior: cada recarga
            // baixa a lista inteira, e uma leva de 50 itens não pode virar 50 recargas.
            combine(c.events.registrations, queue) { n, q -> n to q }.drop(1).distinctUntilChanged().collectLatest { (_, q) ->
                delay(if (q.values.any { !it.rejected }) RELOAD_WHILE_SENDING_MS else RELOAD_AFTER_MS)
                load(quiet = true)
            }
        }
    }

    fun onQuery(v: String) {
        _query.value = v
    }

    /** [quiet]: recarrega sem tirar a lista da tela; sem rede, fica o que já estava nela. */
    fun load(quiet: Boolean = false) {
        val silent = quiet && _state.value is ListState.Loaded
        if (!silent) _state.value = ListState.Loading
        loading?.cancel() // só a carga mais recente vale
        loading = viewModelScope.launch {
            when (val res = c.products.list()) {
                is ApiResult.Ok -> if (!silent || !res.value.offline) _state.value = ListState.Loaded(res.value.items, res.value.offline)
                is ApiResult.Failure -> if (!silent) _state.value = ListState.Failed(res.error.toMessage())
            }
        }
    }

    // ---- vários itens ----

    fun startSelection(first: Product? = null) {
        if (canWrite.value) _selection.value = Selection(listOfNotNull(first))
    }

    fun cancelSelection() {
        _selection.value = null
    }

    fun toggle(p: Product) = _selection.update { s ->
        s?.copy(items = if (p.id in s.ids) s.items.filter { it.id != p.id } else listOf(p) + s.items, notice = null)
    }

    fun toggleScanner() {
        lastRaw = null
        _selection.update { it?.copy(scanning = !it.scanning, notice = null) }
    }

    /** A câmera repete a mesma leitura enquanto o código está na frente dela: só conta de novo depois de 3 s sem vê-lo. */
    fun onScan(raw: String, nowMs: Long = System.currentTimeMillis(), added: () -> Unit = {}) {
        if (_selection.value?.scanning != true) return
        val repeated = raw == lastRaw && nowMs - lastSeenMs < 3_000
        lastRaw = raw
        lastSeenMs = nowMs
        if (repeated) return
        val loaded = (_state.value as? ListState.Loaded)?.items.orEmpty()
        val code = parseScannedCode(raw)
        viewModelScope.launch {
            val res = when (code) {
                ScannedCode.Empty, is ScannedCode.Invite -> return@launch
                is ScannedCode.ProductId -> loaded.firstOrNull { it.id == code.id }?.let { ApiResult.Ok(it) } ?: c.products.product(code.id)
                is ScannedCode.Sku -> loaded.firstOrNull { it.sku == code.sku }?.let { ApiResult.Ok(it) } ?: c.products.lookupSku(code.sku)
            }
            var isNew = false
            _selection.update { s ->
                isNew = false
                when {
                    s == null -> null
                    res is ApiResult.Ok && res.value.id in s.ids -> s.copy(notice = "${res.value.shortTitle()} já está na seleção.")
                    res is ApiResult.Ok -> {
                        isNew = true
                        s.copy(items = listOf(res.value) + s.items, notice = "${res.value.shortTitle()} entrou na seleção.")
                    }
                    else -> s.copy(notice = scanFailure((res as ApiResult.Failure).error))
                }
            }
            if (isNew) added()
        }
    }

    private companion object {
        const val RELOAD_AFTER_MS = 500L
        const val RELOAD_WHILE_SENDING_MS = 5_000L
    }
}

private fun ApiError.isNotFound(): Boolean = (this as? ApiError.Http)?.status == 404

private fun scanFailure(error: ApiError): String = if (error.isNotFound()) "Código não reconhecido" else error.toMessage()

data class NewProductState(
    val name: String = "", val sku: String = "", val origin: String = "", val lot: String = "", val description: String = "",
    val saving: Boolean = false, val error: String? = null, val created: Product? = null,
) {
    val canSubmit: Boolean get() = name.isNotBlank() && sku.isNotBlank() && !saving
}

class NewProductViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(NewProductState())
    val state: StateFlow<NewProductState> = _state

    fun edit(change: (NewProductState) -> NewProductState) = _state.update { change(it).copy(error = null) }

    fun submit() {
        val s = _state.value
        if (!s.canSubmit) return
        _state.update { it.copy(saving = true, error = null) }
        viewModelScope.launch {
            when (val res = c.products.create(s.name, s.sku, s.origin, s.lot, s.description)) {
                is ApiResult.Ok -> _state.update { it.copy(saving = false, created = res.value) }
                is ApiResult.Failure -> _state.update {
                    it.copy(saving = false, error = (res.error as? ApiError.Http)?.takeIf { e -> e.status == 409 }?.let { "SKU já cadastrado: ${s.sku.trim()}" } ?: res.error.toMessage())
                }
            }
        }
    }
}

// ---------------- detalhe ----------------

sealed interface DetailState {
    data object Loading : DetailState
    data class Loaded(val detail: ProductDetail) : DetailState
    data class Failed(val message: String) : DetailState

    /** Não é da empresa de quem entrou (ou não existe): a tela mostra o que é público. */
    data object NotOurs : DetailState
}

sealed interface VerifyState {
    data object Idle : VerifyState
    data object Running : VerifyState
    data class Done(val report: VerificationReport) : VerifyState
    data class Failed(val message: String) : VerifyState
}

/**
 * Recebe só o que usa (carga do detalhe, verificação, fila do produto e sessão), para os testes JVM controlarem a ordem
 * das respostas e o tempo das esperas; o construtor secundário liga isso ao container.
 */
class ProductDetailViewModel(
    private val loadDetail: suspend () -> ApiResult<ProductDetail>,
    private val loadVerification: suspend () -> ApiResult<VerificationReport>,
    queue: Flow<List<OutboxEntity>>,
    session: Flow<StoredSession?>,
    private val loadChainId: suspend () -> Long? = { null },
) : ViewModel() {
    constructor(c: AppDeps, productId: String) : this(
        loadDetail = { c.products.detail(productId) },
        loadVerification = { c.api.verification(productId) },
        queue = c.outboxDao.observeByProduct(productId),
        session = c.sessionStore.session,
        loadChainId = { (c.api.blockchainStatus() as? ApiResult.Ok)?.value?.chainId },
    )

    private val _state = MutableStateFlow<DetailState>(DetailState.Loading)
    val state: StateFlow<DetailState> = _state
    private val _verify = MutableStateFlow<VerifyState>(VerifyState.Idle)
    val verify: StateFlow<VerifyState> = _verify

    /** Rede das provas, para o link do Etherscan. Vem à parte: a tela não espera por ela, só fica sem o link até chegar. */
    private val _chainId = MutableStateFlow<Long?>(null)
    val chainId: StateFlow<Long?> = _chainId
    private var chainIdJob: Job? = null

    val canWrite: StateFlow<Boolean> = session.map { it?.user?.role?.canWrite == true }
        .stateIn(viewModelScope, SharingStarted.Eagerly, false)

    // Cada carga ganha um número; só a mais recente grava na tela (uma resposta lenta e antiga não desfaz uma nova).
    private var loadGen = 0

    // O mesmo para o veredito: recarga que o invalida também descarta a conferência que ainda estava a caminho.
    private var verifyGen = 0

    init {
        load()
        // A fila deste produto muda quando o WorkManager entrega um evento (ou o servidor o recusa). Compara a fila de
        // agora com a que a tela mostra, em vez de "pular a primeira emissão": assim uma mudança que ocorre durante a
        // carga também é pega, assim que a tela fica pronta.
        viewModelScope.launch {
            combine(
                queue.map { q -> q.map { it.clientEventId to it.rejection } }.distinctUntilChanged(),
                _state,
            ) { queue, s ->
                val shown = (s as? DetailState.Loaded)?.detail?.pending?.let(::pendingQueueKey)
                shown != null && shown != queue
            }.filter { it }.collect { load(quiet = true) }
        }
    }

    /** [quiet]: recarrega sem piscar o indicador e sem trocar a tela por erro; só vale quando já há dados na tela. */
    fun load(quiet: Boolean = false) {
        val silent = quiet && _state.value is DetailState.Loaded
        val gen = ++loadGen
        if (!silent) {
            _state.value = DetailState.Loading
            discardVerdict() // recarga completa: o veredito antigo não vale mais
        }
        viewModelScope.launch {
            val res = loadDetail()
            if (gen != loadGen) return@launch // chegou uma carga mais nova: esta resposta é velha
            if (silent) {
                if (res is ApiResult.Failure) return@launch // mantém a tela boa
                val shown = (_state.value as? DetailState.Loaded)?.detail
                if (res is ApiResult.Ok) {
                    if (ignoreSilentRefresh(shown?.fromCache, res.value.fromCache)) return@launch
                    // O veredito só cai quando os eventos de fato mudaram (evento novo ou prova registrada).
                    if (shown?.events?.let(::timelineFingerprint) != timelineFingerprint(res.value.events)) discardVerdict()
                }
            }
            _state.value = when (res) {
                is ApiResult.Ok -> DetailState.Loaded(res.value)
                is ApiResult.Failure -> if (res.error.isNotFound()) DetailState.NotOurs else DetailState.Failed(res.error.toMessage())
            }
            // Só pergunta a rede enquanto não a sabe e há transação para ligar, um pedido por vez.
            val hasTx = (res as? ApiResult.Ok)?.value?.let { d -> !d.fromCache && d.events.any { it.onChainTxHash != null } } == true
            if (_chainId.value == null && hasTx && chainIdJob?.isActive != true) chainIdJob = launch { _chainId.value = loadChainId() }
        }
    }

    private fun discardVerdict() {
        verifyGen++
        _verify.value = VerifyState.Idle
    }

    /**
     * Enquanto houver prova aguardando registro na blockchain, consulta de novo em silêncio, com esperas crescentes e um
     * limite. A tela chama isto só enquanto está visível (ver [ProductDetailScreen]); cancelar a chamada encerra a consulta.
     */
    suspend fun watchPendingProofs() {
        _state.map { s -> (s as? DetailState.Loaded)?.detail?.let { pendingProofIds(it.events, it.fromCache) }.orEmpty() }
            .distinctUntilChanged() // o mesmo conjunto pendente não reinicia as tentativas; um novo pendente, sim
            .collectLatest { pending ->
                if (pending.isEmpty()) return@collectLatest
                var attempt = 0
                while (true) {
                    delay(proofRefreshDelayMs(attempt++) ?: return@collectLatest)
                    load(quiet = true)
                }
            }
    }

    /** A verificação é pública no servidor, mas só faz sentido online: o selo verde exige a blockchain. */
    fun verifyIntegrity() {
        if (_verify.value == VerifyState.Running) return
        _verify.value = VerifyState.Running
        val gen = ++verifyGen
        viewModelScope.launch {
            val res = loadVerification()
            if (gen != verifyGen) return@launch // a tela foi recarregada no meio: este resultado não vale mais
            _verify.value = when (res) {
                is ApiResult.Ok -> {
                    val shown = (_state.value as? DetailState.Loaded)?.detail?.events?.mapTo(hashSetOf()) { it.id }.orEmpty()
                    // O servidor guarda o relatório por alguns segundos: pode ser anterior a um evento que a tela já mostra.
                    if (verificationCoversTimeline(res.value.events.mapTo(hashSetOf()) { it.eventId }, shown)) VerifyState.Done(res.value)
                    else VerifyState.Failed("O servidor ainda não conferiu o evento mais recente. Tente de novo em instantes.")
                }
                is ApiResult.Failure -> VerifyState.Failed(res.error.toMessage())
            }
        }
    }
}

// ---------------- item público (sem conta, ou de outra empresa) ----------------

sealed interface PublicState {
    data object Loading : PublicState
    data class Loaded(val item: PublicItem) : PublicState
    data object NotRegistered : PublicState
    data class Failed(val message: String) : PublicState
}

/** [checkMine]: conta de cliente, em que o item pode ser da própria pessoa. */
class PublicItemViewModel(private val c: AppDeps, private val productId: String, private val checkMine: Boolean = false) : ViewModel() {
    private val _mine = MutableStateFlow(false)
    val mine: StateFlow<Boolean> = _mine
    private val _state = MutableStateFlow<PublicState>(PublicState.Loading)
    val state: StateFlow<PublicState> = _state
    private val _photo = MutableStateFlow<ByteArray?>(null)
    val photo: StateFlow<ByteArray?> = _photo

    init {
        load()
    }

    fun load() {
        _state.value = PublicState.Loading
        viewModelScope.launch {
            when (val res = c.api.publicItem(productId)) {
                is ApiResult.Ok -> {
                    // Antes de mostrar: sem isso, o próprio dono veria "tem dono" e a tela mudaria em seguida.
                    _mine.value = checkMine && res.value.ownership?.hasOwner == true && c.api.myItem(productId) is ApiResult.Ok
                    _state.value = PublicState.Loaded(res.value)
                    _photo.value = res.value.photoId?.let { c.api.photo(it) } // depois: a tela não espera pela foto
                }
                is ApiResult.Failure -> _state.value = if (res.error.isNotFound()) PublicState.NotRegistered else PublicState.Failed(res.error.toMessage())
            }
        }
    }
}

// ---------------- novo evento ----------------

data class NewEventState(
    val status: String? = null, val location: String = "", val description: String = "",
    val attachLocation: Boolean = false, val locationDenied: Boolean = false, val locating: Boolean = false,
    val saving: Boolean = false, val error: String? = null,
) {
    val canSubmit: Boolean get() = status != null && !saving
}

// ---------------- QR code do produto ----------------

sealed interface QrState {
    data object Loading : QrState
    data class Ready(val product: Product, val url: String) : QrState
    data class Failed(val message: String) : QrState
}

class ProductQrViewModel(private val c: AppDeps, private val productId: String, private val host: String) : ViewModel() {
    private val _state = MutableStateFlow<QrState>(QrState.Loading)
    val state: StateFlow<QrState> = _state

    init {
        load()
    }

    fun load() {
        _state.value = QrState.Loading
        viewModelScope.launch {
            _state.value = when (val res = c.products.product(productId)) {
                is ApiResult.Ok -> QrState.Ready(res.value, productPublicUrl(host, res.value.id))
                is ApiResult.Failure -> QrState.Failed(res.error.toMessage())
            }
        }
    }
}

sealed interface EventDone {
    data object Sent : EventDone
    data object Queued : EventDone
}

/** Quem recebe a etapa: um item, com número e etapa atual, ou só a quantidade. */
sealed interface EventTarget {
    data class One(val product: Product?) : EventTarget
    data class Many(val count: Int) : EventTarget
}

class NewEventViewModel(private val c: AppDeps, private val productIds: List<String>) : ViewModel() {
    private val _state = MutableStateFlow(NewEventState())
    val state: StateFlow<NewEventState> = _state
    private val _done = MutableStateFlow<EventDone?>(null)
    val done: StateFlow<EventDone?> = _done
    private val _target = MutableStateFlow(if (productIds.size == 1) EventTarget.One(null) else EventTarget.Many(productIds.size))
    val target: StateFlow<EventTarget> = _target

    init {
        // Só para dizer na tela de qual item se trata: sem isso, dá para registrar do mesmo jeito.
        if (productIds.size == 1) viewModelScope.launch {
            (c.products.product(productIds.single()) as? ApiResult.Ok)?.let { _target.value = EventTarget.One(it.value) }
        }
    }

    fun edit(change: (NewEventState) -> NewEventState) = _state.update { change(it).copy(error = null) }

    /** [coordinates] vem do GPS quando "anexar localização" está ligada; nulo registra o evento sem ela. */
    fun submit(coordinates: com.tracknode.app.core.Coordinates?) {
        val s = _state.value
        val status = s.status ?: return
        if (s.saving || productIds.isEmpty()) return
        _state.update { it.copy(saving = true, error = null) }
        viewModelScope.launch {
            val events = productIds.map { NewEvent(it, status, s.location, s.description, coordinates?.latitude, coordinates?.longitude, coordinates?.accuracyMeters) }
            when (val res = if (events.size == 1) c.events.register(events.single()) else c.events.registerMany(events)) {
                is RegisterResult.Sent -> _done.value = EventDone.Sent
                RegisterResult.Queued -> _done.value = EventDone.Queued
                is RegisterResult.Failed -> _state.update { it.copy(saving = false, error = res.error.toMessage()) }
            }
        }
    }
}

// ---------------- escanear ----------------

data class ScanState(val typed: String = "", val searching: Boolean = false, val error: String? = null)

/** [visitor]: cliente ou sem conta. Só o QR serve, porque a busca por código é da equipe. */
class ScanViewModel(private val c: AppDeps, private val visitor: Boolean = false) : ViewModel() {
    private val _state = MutableStateFlow(ScanState())
    val state: StateFlow<ScanState> = _state
    private var lastRaw: String? = null
    private var lastAtMs = 0L

    fun onTyped(v: String) = _state.update { it.copy(typed = v, error = null) }

    /** [raw] vem da câmera ou do campo. A câmera repete a mesma leitura várias vezes: ignora repetição em 3 s. */
    fun handle(raw: String, fromCamera: Boolean, nowMs: Long = System.currentTimeMillis(), invite: ((code: String) -> Unit)? = null, open: (productId: String) -> Unit) {
        if (_state.value.searching) return
        if (fromCamera && raw == lastRaw && nowMs - lastAtMs < 3_000) return
        lastRaw = raw
        lastAtMs = nowMs
        when (val code = parseScannedCode(raw)) {
            ScannedCode.Empty -> Unit
            is ScannedCode.ProductId -> {
                _state.update { it.copy(error = null) }
                open(code.id)
            }
            is ScannedCode.Invite -> {
                val refusal = if (visitor) "Este é um convite de transferência. Entre na sua conta para receber o item." else "Este é um convite de transferência. Só uma conta de cliente pode receber o item."
                _state.update { it.copy(error = if (invite == null) refusal else null) }
                invite?.invoke(code.code)
            }
            is ScannedCode.Sku -> if (visitor) _state.update { it.copy(error = "Este código não é um QR do TrackNode.") } else {
                _state.update { it.copy(searching = true, error = null) }
                viewModelScope.launch {
                    when (val res = c.products.lookupSku(code.sku)) {
                        is ApiResult.Ok -> {
                            _state.update { it.copy(searching = false) }
                            open(res.value.id)
                        }
                        is ApiResult.Failure -> _state.update {
                            it.copy(searching = false, error = scanFailure(res.error))
                        }
                    }
                }
            }
        }
    }
}

// ---------------- perfil e usuários ----------------

class ProfileViewModel(private val c: AppDeps) : ViewModel() {
    val user: StateFlow<User?> = c.sessionStore.session.map { it?.user }.stateIn(viewModelScope, SharingStarted.Eagerly, null)
    private val _pending = MutableStateFlow(0)
    val pendingEvents: StateFlow<Int> = _pending

    fun refresh() {
        viewModelScope.launch { _pending.value = c.outboxDao.countSendable() }
    }

    fun logout() {
        viewModelScope.launch { c.logout() }
    }
}

data class UsersState(
    val users: List<User> = emptyList(), val loading: Boolean = true, val saving: Boolean = false,
    val email: String = "", val password: String = "", val role: Role = Role.OPERATOR,
    val error: String? = null, val notice: String? = null,
) {
    val canCreate: Boolean get() = email.isNotBlank() && password.length >= MIN_PASSWORD && !saving

    companion object {
        const val MIN_PASSWORD = 12
    }
}

class UsersViewModel(private val c: AppDeps) : ViewModel() {
    private val _state = MutableStateFlow(UsersState())
    val state: StateFlow<UsersState> = _state
    val selfId: StateFlow<String?> = c.sessionStore.session.map { it?.user?.id }.stateIn(viewModelScope, SharingStarted.Eagerly, null)

    init {
        load()
    }

    fun edit(change: (UsersState) -> UsersState) = _state.update { change(it).copy(error = null, notice = null) }

    fun load() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            when (val res = c.api.listUsers()) {
                is ApiResult.Ok -> _state.update { it.copy(loading = false, users = res.value.sortedBy { u -> u.email }) }
                is ApiResult.Failure -> _state.update { it.copy(loading = false, error = res.error.toMessage()) }
            }
        }
    }

    fun create() {
        val s = _state.value
        if (!s.canCreate) return
        run("Usuário cadastrado") { c.api.createUser(CreateUserRequest(s.email.trim(), s.password, s.role.name)) }
    }

    fun setRole(user: User, role: Role) {
        if (user.role != role) run("Perfil alterado") { c.api.updateUser(user.id, UpdateUserRequest(role = role.name)) }
    }

    fun toggleActive(user: User) = run(if (user.active) "Usuário desativado" else "Usuário reativado") { c.api.updateUser(user.id, UpdateUserRequest(active = !user.active)) }

    fun setPassword(user: User, password: String) {
        if (password.length < UsersState.MIN_PASSWORD) {
            _state.update { it.copy(error = "A senha precisa de pelo menos ${UsersState.MIN_PASSWORD} caracteres.") }
            return
        }
        run("Senha alterada") { c.api.updateUser(user.id, UpdateUserRequest(password = password)) }
    }

    private fun run(notice: String, call: suspend () -> ApiResult<User>) {
        _state.update { it.copy(saving = true, error = null, notice = null) }
        viewModelScope.launch {
            when (val res = call()) {
                is ApiResult.Ok -> {
                    _state.update { it.copy(saving = false, notice = notice, email = "", password = "") }
                    load()
                }
                is ApiResult.Failure -> _state.update { it.copy(saving = false, error = res.error.toMessage()) }
            }
        }
    }
}
