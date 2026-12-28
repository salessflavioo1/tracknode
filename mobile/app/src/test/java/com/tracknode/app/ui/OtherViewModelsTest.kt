package com.tracknode.app.ui

import com.tracknode.app.AppDeps
import com.tracknode.app.data.FakeEventDao
import com.tracknode.app.data.FakeOutboxDao
import com.tracknode.app.data.FakeProductDao
import com.tracknode.app.data.InMemorySessionStore
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.HttpExecutor
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.repo.EventRepository
import com.tracknode.app.data.repo.OutboxScheduler
import com.tracknode.app.data.repo.ProductRepository
import com.tracknode.app.data.session.SessionManager
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.User
import com.tracknode.app.domain.inviteQrText
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/** Container de teste: os ViewModels recebem [AppDeps], então rodam na JVM com fakes no lugar do Room e do Keystore. */
class TestDeps(baseUrl: String = "http://127.0.0.1:9/", session: StoredSession? = StoredSession("acc", Long.MAX_VALUE, "ref", User("u1", "op@x.example", Role.OPERATOR, true))) : AppDeps {
    private val json = Json { ignoreUnknownKeys = true }
    private val http = HttpExecutor(OkHttpClient(), baseUrl.toHttpUrl()) // sem baseUrl, o teste não usa a rede
    override val outboxDao = FakeOutboxDao()
    override val sessionStore = InMemorySessionStore(session)
    override val sessions = SessionManager(AuthApi(http, json), sessionStore)
    override val api = TrackNodeApi(http, sessions, json)
    val productDao = FakeProductDao()
    override val products = ProductRepository(api, productDao, FakeEventDao(), outboxDao)
    var scheduled = 0
    override val outboxScheduler = OutboxScheduler { scheduled++ }
    override val events = EventRepository(api, outboxDao, outboxScheduler)
    override val company = com.tracknode.app.data.repo.CompanyRepository(
        api,
        object : com.tracknode.app.data.repo.CompanyCache {
            override fun read(): String? = null
            override fun write(value: String?) = Unit
        },
        json,
    )
    var loggedOut = 0
    override suspend fun logout() {
        loggedOut++
    }
}

@OptIn(ExperimentalCoroutinesApi::class)
class OtherViewModelsTest {
    private val main = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(main)

    @After
    fun tearDown() = Dispatchers.resetMain()

    @Test
    fun `scan abre o produto do QR e ignora a mesma leitura da camera por 3 s`() {
        val vm = ScanViewModel(TestDeps())
        val opened = mutableListOf<String>()
        val qr = "https://verificar.tracknode.example/v/11111111-1111-4111-a111-111111111111"
        vm.handle(qr, fromCamera = true, nowMs = 0) { opened += it }
        vm.handle(qr, fromCamera = true, nowMs = 2_999) { opened += it }
        vm.handle(qr, fromCamera = true, nowMs = 3_000) { opened += it }
        assertEquals(listOf("11111111-1111-4111-a111-111111111111", "11111111-1111-4111-a111-111111111111"), opened)
    }

    @Test
    fun `visitante so abre QR do TrackNode, sem buscar codigo no servidor`() {
        val vm = ScanViewModel(TestDeps(), visitor = true)
        val opened = mutableListOf<String>()
        vm.handle("7891234567895", fromCamera = true, nowMs = 0) { opened += it }
        assertEquals("Este código não é um QR do TrackNode.", vm.state.value.error)
        assertTrue(!vm.state.value.searching)
        vm.handle("11111111-1111-4111-a111-111111111111", fromCamera = true, nowMs = 1) { opened += it }
        assertEquals(1, opened.size)
        assertEquals(null, vm.state.value.error)
    }

    @Test
    fun `convite de transferencia so abre para quem pode receber`() {
        val qr = inviteQrText("K7QM-4XRT-9BWE")
        val received = mutableListOf<String>()
        val customer = ScanViewModel(TestDeps(), visitor = true)
        customer.handle(qr, fromCamera = true, nowMs = 0, invite = { received += it }) { error("não é produto") }
        assertEquals(listOf("K7QM4XRT9BWE"), received)
        assertEquals(null, customer.state.value.error)

        val visitor = ScanViewModel(TestDeps(), visitor = true)
        visitor.handle(qr, fromCamera = true, nowMs = 0) { error("não é produto") }
        assertTrue(visitor.state.value.error!!.contains("Entre na sua conta"))
        val team = ScanViewModel(TestDeps())
        team.handle(qr, fromCamera = true, nowMs = 0) { error("não é produto") }
        assertTrue(team.state.value.error!!.contains("Só uma conta de cliente"))
    }

    @Test
    fun `sair pelo perfil chama o logout que apaga os dados do aparelho`() = runTest(main) {
        val deps = TestDeps()
        ProfileViewModel(deps).logout()
        runCurrent()
        assertEquals(1, deps.loggedOut)
    }

    @Test
    fun `home pede o envio da fila na hora`() {
        val deps = TestDeps()
        HomeViewModel(deps).syncNow()
        assertTrue(deps.scheduled == 1)
    }
}
