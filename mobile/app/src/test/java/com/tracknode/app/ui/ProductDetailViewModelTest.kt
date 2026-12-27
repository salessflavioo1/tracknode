package com.tracknode.app.ui

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.repo.ProductDetail
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.domain.VerificationReport
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class ProductDetailViewModelTest {
    private val main = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() = Dispatchers.resetMain()

    private fun event(id: String, tx: String?) = TimelineEvent(
        id, "p1", "STORED", "RECEIPT", null, null, "2026-12-05T11:20:00.000000Z", null, null, null, "c-$id", "2026-12-05T11:20:00Z",
        proofHash = "a".repeat(64), onChainTxHash = tx,
    )

    private fun detail(name: String = "Café", events: List<TimelineEvent> = emptyList()) = ProductDetail(
        Product("p1", name, "sku-1", null, null, null, "CREATED"), events, pending = emptyList(), fromCache = false, eventsUnknown = false,
    )

    private fun vm(loadChainId: suspend () -> Long? = { null }, loadDetail: suspend () -> ApiResult<ProductDetail>) = ProductDetailViewModel(
        loadDetail = loadDetail,
        loadVerification = { ApiResult.Failure(ApiError.Network) },
        queue = MutableStateFlow(emptyList<OutboxEntity>()),
        session = flowOf(null),
        loadChainId = loadChainId,
    )

    private fun shownName(vm: ProductDetailViewModel) = (vm.state.value as DetailState.Loaded).detail.product.name

    @Test
    fun `resposta atrasada de uma carga antiga nao sobrescreve a carga mais nova`() = runTest(main) {
        val replies = mutableListOf<CompletableDeferred<ApiResult<ProductDetail>>>()
        val vm = vm { CompletableDeferred<ApiResult<ProductDetail>>().also { replies += it }.await() }
        runCurrent() // a carga do init fica esperando a rede
        vm.load()
        runCurrent()
        assertEquals(2, replies.size)

        replies[1].complete(ApiResult.Ok(detail("Novo")))
        runCurrent()
        replies[0].complete(ApiResult.Ok(detail("Antigo")))
        runCurrent()

        assertEquals("Novo", shownName(vm))
    }

    @Test
    fun `a rede do link e pedida so quando ha transacao, uma vez, e nao segura a tela`() = runTest(main) {
        var tx: String? = null
        val asked = mutableListOf<CompletableDeferred<Long?>>()
        val vm = vm(loadChainId = { CompletableDeferred<Long?>().also { asked += it }.await() }) { ApiResult.Ok(detail(events = listOf(event("e1", tx)))) }
        runCurrent()
        assertEquals("prova pendente não tem link", 0, asked.size)

        tx = "0x" + "b".repeat(64)
        vm.load(quiet = true)
        runCurrent()
        assertEquals("a tela aparece sem esperar a rede", tx, (vm.state.value as DetailState.Loaded).detail.events.single().onChainTxHash)
        vm.load(quiet = true)
        runCurrent()
        assertEquals("um pedido por vez, mesmo com outra carga no meio", 1, asked.size)
        asked.single().complete(11_155_111)
        runCurrent()
        assertEquals(11_155_111L, vm.chainId.value)

        vm.load()
        runCurrent()
        assertEquals("já sabe a rede: não pergunta de novo", 1, asked.size)
    }

    @Test
    fun `recarga silenciosa que falha mantem a tela que ja estava boa`() = runTest(main) {
        var fail = false
        val vm = vm { if (fail) ApiResult.Failure(ApiError.Network) else ApiResult.Ok(detail("Café")) }
        runCurrent()
        fail = true
        vm.load(quiet = true)
        runCurrent()
        assertEquals("Café", shownName(vm))
    }

    @Test
    fun `item de outra empresa leva a ficha publica, e servidor com problema nao`() = runTest(main) {
        var status = 404
        val vm = vm { ApiResult.Failure(ApiError.Http(status, null, "x")) }
        runCurrent()
        assertEquals(DetailState.NotOurs, vm.state.value)
        status = 500
        vm.load()
        runCurrent()
        assertTrue(vm.state.value is DetailState.Failed)
    }

    @Test
    fun `prova pendente consulta de novo em silencio com esperas crescentes e para quando a prova registra`() = runTest(main) {
        var calls = 0
        var registered = false
        val vm = vm {
            calls++
            ApiResult.Ok(detail(events = listOf(event("e1", tx = if (registered) "0x" + "b".repeat(64) else null))))
        }
        runCurrent()
        val watch = launch { vm.watchPendingProofs() }
        runCurrent()
        assertEquals(1, calls)

        advanceTimeBy(2_999); runCurrent()
        assertEquals("antes de 3 s não consulta", 1, calls)
        advanceTimeBy(1); runCurrent()
        assertEquals(2, calls)
        advanceTimeBy(5_000); runCurrent()
        assertEquals(3, calls)

        registered = true
        advanceTimeBy(8_000); runCurrent()
        assertEquals(4, calls)
        advanceTimeBy(10 * 60_000); runCurrent()
        assertEquals("com a prova registrada, para de consultar", 4, calls)
        watch.cancel()
    }

    @Test
    fun `prova que nunca registra para depois das tentativas previstas`() = runTest(main) {
        var calls = 0
        val vm = vm { calls++; ApiResult.Ok(detail(events = listOf(event("e1", tx = null)))) }
        runCurrent()
        val watch = launch { vm.watchPendingProofs() }
        advanceTimeBy(10 * 60_000); runCurrent()
        assertEquals("a carga inicial e mais 6 consultas (3 s … 30 s)", 7, calls)
        watch.cancel()
    }
}
