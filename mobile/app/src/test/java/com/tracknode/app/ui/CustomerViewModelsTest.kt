package com.tracknode.app.ui

import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.OwnerNotice
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.User
import com.tracknode.app.ui.customer.ChangePasswordViewModel
import com.tracknode.app.ui.customer.ClaimViewModel
import com.tracknode.app.ui.customer.DeleteAccountViewModel
import com.tracknode.app.ui.customer.InviteState
import com.tracknode.app.ui.customer.InviteViewModel
import com.tracknode.app.ui.customer.Load
import com.tracknode.app.ui.customer.MyItemViewModel
import com.tracknode.app.ui.customer.MyItemsViewModel
import com.tracknode.app.ui.customer.ReceiveViewModel
import com.tracknode.app.ui.customer.ResetPasswordViewModel
import com.tracknode.app.ui.customer.SignupViewModel
import com.tracknode.app.ui.customer.itemsLeft
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import mockwebserver3.Dispatcher
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import mockwebserver3.RecordedRequest
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList

/** As telas do cliente contra um servidor simulado: rota → respostas em ordem (a última se repete). */
@OptIn(ExperimentalCoroutinesApi::class)
class CustomerViewModelsTest {
    private val id = "11111111-1111-4111-a111-111111111111"
    private val server = MockWebServer()
    private val replies = ConcurrentHashMap<String, MutableList<MockResponse>>()
    private val calls = CopyOnWriteArrayList<Pair<String, String>>()
    private val customer = StoredSession("acc", Long.MAX_VALUE, "ref", User("c1", "carla@exemplo.example", Role.CUSTOMER, true))

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val key = "${request.method} ${request.url.encodedPath.removePrefix("/api/v1")}"
                calls += key to request.body?.utf8().orEmpty()
                val list = replies[key] ?: return reply(404, """{"error":{"code":"not_found","message":"item não encontrado"}}""")
                return synchronized(list) { if (list.size > 1) list.removeAt(0) else list.first() }
            }
        }
        server.start()
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
        server.close()
    }

    private fun deps(session: StoredSession? = customer) = TestDeps(server.url("/").toString(), session)
    private fun reply(code: Int, body: String = "") = MockResponse.Builder().code(code).body(body).build()
    private fun refusal(code: Int, error: String, message: String) = reply(code, """{"error":{"code":"$error","message":"$message"}}""")
    private fun on(route: String, vararg r: MockResponse) { replies[route] = r.toMutableList() }
    private fun bodies(route: String) = calls.filter { it.first == route }.map { it.second }
    private fun <T> StateFlow<T>.await(ok: (T) -> Boolean): T = runBlocking { withTimeout(5_000) { first(ok) } }

    private fun owned(extra: String = "") =
        """{"productId":"$id","name":"Jaqueta X","sku":"JAQX-0007","status":"SOLD","collection":"Inverno","companyName":"Ateliê Norte","photoUrl":"/api/v1/public/photos/f1",
            "serialNumber":7,"editionSize":50,"since":"2026-12-27T12:00:00.000000Z","notice":null,"noticeAt":null,"transferExpiresAt":null$extra}"""

    private fun public(ownership: String = """{"hasOwner":true,"notice":null,"noticeAt":null}""") =
        """{"product":{"id":"$id","name":"Jaqueta X","sku":"JAQX-0007","status":"SOLD","ownership":$ownership},"seal":"INTACT","checkedAt":"2026-12-27T12:00:00.000000Z","events":[]}"""

    private fun session(access: String) = """{"accessToken":"$access","accessExpiresAt":"2099-01-01T00:00:00.000000Z","refreshToken":"r-$access","refreshExpiresAt":"2099-01-01T00:00:00.000000Z",
        "user":{"id":"c1","email":"carla@exemplo.example","role":"CUSTOMER","active":true}}"""

    @Test
    fun `criar conta - codigo errado mantem a pessoa na tela e o certo abre a sessao`() {
        on("POST /auth/signup", reply(204))
        on("POST /auth/signup/confirm", refusal(422, "invalid_code", "Código incorreto ou vencido"), reply(201, session("novo")))
        val d = deps(session = null)
        val vm = SignupViewModel(d)
        vm.edit { it.copy(email = " carla@exemplo.example ", password = "x".repeat(12)) }
        vm.requestCode() // sem aceitar a política nada sai
        assertTrue(calls.isEmpty())
        vm.edit { it.copy(accepted = true) }
        vm.requestCode()
        vm.state.await { it.confirming }
        assertEquals("""{"email":"carla@exemplo.example"}""", bodies("POST /auth/signup").single())

        vm.onCode("111 111 9")
        assertEquals("111111", vm.state.value.code)
        vm.confirm()
        assertEquals("Código incorreto ou vencido", vm.state.await { it.error != null }.error)
        assertTrue(vm.state.value.confirming)
        vm.onCode("482913")
        vm.confirm()
        val saved = runBlocking { withTimeout(5_000) { d.sessionStore.session.first { it != null } } }
        assertEquals(Role.CUSTOMER, saved!!.user.role)
        assertTrue(bodies("POST /auth/signup/confirm").last().contains("\"acceptedPrivacy\":true"))
    }

    @Test
    fun `pedir outro codigo cedo demais explica a espera`() {
        on("POST /auth/signup", reply(204), reply(429))
        val vm = SignupViewModel(deps(null))
        vm.edit { it.copy(email = "a@b.example", password = "x".repeat(12), accepted = true) }
        vm.requestCode()
        vm.state.await { it.confirming && !it.busy }
        vm.resend()
        assertTrue(vm.state.await { it.error != null }.error!!.contains("Aguarde um minuto"))
        assertTrue(vm.state.value.confirming)
    }

    @Test
    fun `esqueci a senha exige o e-mail e a senha nova ja entra`() {
        on("POST /auth/password-reset", reply(204))
        on("POST /auth/password-reset/confirm", reply(200, session("s2")))
        val d = deps(null)
        val login = LoginViewModel(d)
        login.forgotPassword { error("sem e-mail não pede código") }
        assertTrue(login.state.value.error!!.contains("e-mail"))
        login.onEmail("carla@exemplo.example")
        val sent = CompletableDeferred<String>()
        login.forgotPassword { sent.complete(it) }
        assertEquals("carla@exemplo.example", runBlocking { withTimeout(5_000) { sent.await() } })

        val vm = ResetPasswordViewModel(d, "carla@exemplo.example")
        vm.onCode("482913")
        vm.onPassword("x".repeat(11))
        assertFalse(vm.state.value.canSubmit)
        vm.onPassword("x".repeat(12))
        vm.submit()
        assertEquals("s2", runBlocking { withTimeout(5_000) { d.sessionStore.session.first { it != null } } }!!.accessToken)
    }

    @Test
    fun `codigo secreto errado explica e nao apaga o que foi digitado`() {
        on("GET /public/verifications/$id", reply(200, public()))
        on("POST /my/items", refusal(422, "invalid_code", "Código incorreto ou que já não vale"), refusal(409, "item_owned", "item já tem dono"), reply(201, owned()))
        val vm = ClaimViewModel(deps(), id)
        vm.onCode("aaaa-bbbb-cccc")
        var done = false
        vm.submit { done = true }
        assertEquals("Código incorreto ou que já não vale", vm.state.await { it.error != null }.error)
        assertEquals("AAAABBBBCCCC", vm.state.value.code)
        vm.onCode("AAAABBBBCCCC")
        vm.submit { done = true }
        assertEquals("Item já tem dono", vm.state.await { it.error != null }.error)
        assertFalse(done)
        vm.onCode("AAAABBBBCCCC")
        vm.submit { done = true }
        vm.state.await { it.code.isEmpty() }
        assertTrue(bodies("POST /my/items").all { it == """{"productId":"$id","secretCode":"AAAABBBBCCCC"}""" })
    }

    @Test
    fun `lista que nao atualiza continua na tela com o aviso`() {
        on("GET /my/items", reply(200, "[${owned()}]"), reply(503))
        val vm = MyItemsViewModel(deps())
        vm.refresh()
        val item = (vm.items.await { it is Load.Ready } as Load.Ready).value.single()
        assertEquals("Ateliê Norte · Inverno", item.item.from)
        assertEquals("f1", item.item.photoId)
        vm.refresh()
        vm.stale.await { it != null }
        assertTrue(vm.items.value is Load.Ready)
    }

    @Test
    fun `item que mudou de dono avisa em vez de mostrar erro`() {
        on("GET /my/items/$id", reply(200, owned()), refusal(404, "not_found", "item não encontrado"))
        val vm = MyItemViewModel(deps(), id)
        vm.refresh()
        assertNull("sem verificação não há veredito", (vm.state.await { it is Load.Ready } as Load.Ready).value.report)
        vm.publish(OwnerNotice.STOLEN) { error("não publicou") } // rota responde 404: já não é dela
        assertTrue(vm.gone.await { it })
        assertEquals("""{"notice":"STOLEN"}""", bodies("PUT /my/items/$id/notice").single())
    }

    @Test
    fun `selo pendente e consultado de novo sozinho ate a prova sair`() = runBlocking {
        on("GET /my/items/$id", reply(200, owned()))
        on("GET /public/verifications/$id", reply(200, public().replace("INTACT", "PENDING")), reply(200, public()))
        val vm = MyItemViewModel(deps(), id)
        vm.refresh()
        vm.state.await { it is Load.Ready }
        val watching = launch(Dispatchers.Default) { vm.watchPendingProof() }
        assertEquals(Seal.INTACT, (vm.state.await { (it as Load.Ready).value.report!!.report.seal != Seal.PENDING } as Load.Ready).value.report!!.report.seal)
        watching.cancel()
    }

    @Test
    fun `convite aberto nao e trocado sem a pessoa pedir`() {
        on("GET /my/items/$id", reply(200, owned().replace("\"transferExpiresAt\":null", "\"transferExpiresAt\":\"2026-12-29T18:40:00.000000Z\"")))
        on("POST /my/items/$id/transfer", reply(201, """{"code":"TX4P-8MNC-2HQA","expiresAt":"2026-12-29T20:00:00.000000Z"}"""))
        val vm = InviteViewModel(deps(), id)
        assertEquals(InviteState.AlreadyOpen("2026-12-29T18:40:00.000000Z"), vm.state.await { it !is InviteState.Loading })
        assertTrue(bodies("POST /my/items/$id/transfer").isEmpty())
        vm.replace()
        assertEquals("TX4P-8MNC-2HQA", (vm.state.await { it is InviteState.Open } as InviteState.Open).invite.code)
    }

    @Test
    fun `receber - mostra o item com o selo, e resposta perdida no aceite nao vira erro`() {
        on("POST /transfers/preview", reply(200, owned()))
        on("GET /public/verifications/$id", reply(200, public()))
        on("POST /transfers/accept", refusal(422, "invalid_code", "Código incorreto ou que já não vale"))
        val vm = ReceiveViewModel(deps(), "TX4P-8MNC-2HQA")
        assertEquals(Seal.INTACT, vm.state.await { it.offer != null && !it.busy }.offer!!.seal)
        val done = CompletableDeferred<String>()
        vm.accept { done.complete(it) } // cancelado pelo dono: o item não é desta conta
        assertEquals("Código incorreto ou que já não vale", vm.state.await { it.error != null }.error)
        on("GET /my/items/$id", reply(200, owned())) // o primeiro pedido tinha sido aceito e só a resposta se perdeu
        vm.accept { done.complete(it) }
        assertEquals(id, runBlocking { withTimeout(5_000) { done.await() } })
    }

    @Test
    fun `convite vencido nao mostra item`() {
        on("POST /transfers/preview", refusal(422, "invalid_code", "Código incorreto ou que já não vale"))
        val vm = ReceiveViewModel(deps(), "TX4P-8MNC-2HQA")
        assertNull(vm.state.await { it.error != null }.offer)
    }

    @Test
    fun `trocar a senha substitui a sessao guardada`() {
        on("POST /account/password", refusal(422, "wrong_password", "Senha incorreta"), reply(200, session("depois")))
        val d = deps()
        val vm = ChangePasswordViewModel(d)
        vm.edit { it.copy(current = "errada", new = "x".repeat(12)) }
        vm.submit { error("não trocou") }
        assertEquals("Senha incorreta", vm.state.await { it.error != null }.error)
        vm.edit { it.copy(current = "certa-certa-1") }
        val done = CompletableDeferred<Unit>()
        vm.submit { done.complete(Unit) }
        runBlocking { withTimeout(5_000) { done.await() } }
        assertEquals("depois", runBlocking { d.sessionStore.read() }!!.accessToken)
    }

    @Test
    fun `excluir a conta so limpa o aparelho quando o servidor confirma`() {
        on("GET /my/items", reply(200, "[${owned()}]"))
        on("POST /account/delete", refusal(422, "wrong_password", "Senha incorreta"), reply(204))
        val d = deps()
        val vm = DeleteAccountViewModel(d)
        assertEquals("Seu item fica sem dono", itemsLeft(vm.state.await { it.items != null }.items))
        vm.onPassword("errada")
        vm.submit()
        vm.state.await { it.error != null }
        assertEquals(0, d.loggedOut)
        vm.onPassword("certa")
        vm.submit()
        runBlocking { withTimeout(5_000) { while (d.loggedOut == 0) kotlinx.coroutines.delay(10) } }
    }

    @Test
    fun `item proprio escaneado e reconhecido, e so a conta de cliente pergunta`() {
        on("GET /public/verifications/$id", reply(200, public()))
        on("GET /my/items/$id", reply(200, owned()))
        val vm = PublicItemViewModel(deps(), id, checkMine = true)
        vm.state.await { it is PublicState.Loaded }
        assertTrue(vm.mine.value)
        calls.clear()
        PublicItemViewModel(deps(), id).state.await { it is PublicState.Loaded }
        assertTrue(bodies("GET /my/items/$id").isEmpty())
    }
}
