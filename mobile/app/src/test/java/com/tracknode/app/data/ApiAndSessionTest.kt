package com.tracknode.app.data

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.CreateEventRequest
import com.tracknode.app.data.api.HttpExecutor
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.session.SessionManager
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.attributesText
import com.tracknode.app.domain.fromText
import com.tracknode.app.domain.numberText
import com.tracknode.app.domain.User
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import mockwebserver3.Dispatcher
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import mockwebserver3.RecordedRequest
import okhttp3.OkHttpClient
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.time.Instant
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

class ApiAndSessionTest {
    private lateinit var server: MockWebServer
    private val json = Json { ignoreUnknownKeys = true }
    private var nowMs = Instant.parse("2026-12-05T12:00:00Z").toEpochMilli()

    private val user = User("u1", "op@tracknode.example", Role.OPERATOR, true)

    @Before
    fun setUp() {
        server = MockWebServer().also { it.start() }
    }

    @After
    fun tearDown() {
        runCatching { server.close() }
    }

    private fun stored(access: String = "acc-1", refresh: String = "ref-1", expiresInMs: Long = 15 * 60_000L) =
        StoredSession(access, nowMs + expiresInMs, refresh, user)

    private fun sessionJson(access: String, refresh: String, expiresAt: String = "2026-12-05T12:15:00.000000Z") = """
        {"accessToken":"$access","accessExpiresAt":"$expiresAt","refreshToken":"$refresh","refreshExpiresAt":"2027-01-04T12:00:00.000000Z",
         "user":{"id":"u1","email":"op@tracknode.example","role":"OPERATOR","active":true}}
    """.trimIndent()

    private fun json(code: Int, body: String) = MockResponse.Builder().code(code).addHeader("Content-Type", "application/json").body(body).build()

    private class Fixture(val api: TrackNodeApi, val sessions: SessionManager, val store: InMemorySessionStore)

    private fun fixture(initial: StoredSession? = stored(), client: OkHttpClient = OkHttpClient()): Fixture {
        val http = HttpExecutor(client, server.url("/"))
        val store = InMemorySessionStore(initial)
        val sessions = SessionManager(AuthApi(http, json), store) { nowMs }
        return Fixture(TrackNodeApi(http, sessions, json), sessions, store)
    }

    private fun takeAll(): List<RecordedRequest> = generateSequence { server.takeRequest(100, TimeUnit.MILLISECONDS) }.toList()

    @Test
    fun `login guarda a sessao com a validade do access token`() = runBlocking {
        server.enqueue(json(200, sessionJson("acc-9", "ref-9")))
        val f = fixture(initial = null)

        assertEquals(ApiResult.Ok(Unit), f.sessions.login("op@tracknode.example", "senha-longa-1234"))

        val saved = f.store.read()!!
        assertEquals("acc-9", saved.accessToken)
        assertEquals("ref-9", saved.refreshToken)
        assertEquals(Instant.parse("2026-12-05T12:15:00Z").toEpochMilli(), saved.accessExpiresAtMs)
        assertEquals(Role.OPERATOR, saved.user.role)
        val req = server.takeRequest()
        assertEquals("/api/v1/auth/login", req.url.encodedPath)
        assertTrue(req.body!!.utf8().contains("\"password\":\"senha-longa-1234\""))
        assertNull("login não envia token", req.headers["Authorization"])
    }

    @Test
    fun `se o aparelho nao consegue guardar a sessao o login falha sem derrubar o app`() = runBlocking {
        server.enqueue(json(200, sessionJson("acc-9", "ref-9")))
        server.enqueue(MockResponse.Builder().code(204).build()) // o logout de limpeza
        val brokenStore = object : com.tracknode.app.data.session.SessionStore by InMemorySessionStore() {
            override suspend fun write(session: StoredSession) = throw java.security.InvalidAlgorithmParameterException("Caller-provided IV not permitted")
        }
        val http = HttpExecutor(OkHttpClient(), server.url("/"))
        val sessions = SessionManager(AuthApi(http, json), brokenStore) { nowMs }

        val res = sessions.login("op@tracknode.example", "senha-longa-1234")

        assertEquals(ApiResult.Failure(ApiError.Storage), res)
        assertEquals("o refresh que não pôde ser guardado é revogado no servidor", "/api/v1/auth/logout", takeAll().last().url.encodedPath)
    }

    @Test
    fun `credencial errada nao grava sessao e devolve o erro do servidor`() = runBlocking {
        server.enqueue(json(401, """{"error":{"code":"invalid_credentials","message":"e-mail ou senha incorretos"}}"""))
        val f = fixture(initial = null)

        val res = f.sessions.login("a@b.example", "errada-errada-12")

        assertEquals(ApiResult.Failure(ApiError.Http(401, "invalid_credentials", "e-mail ou senha incorretos")), res)
        assertNull(f.store.read())
    }

    @Test
    fun `requisicao autenticada leva o Bearer`() = runBlocking {
        server.enqueue(json(200, """[{"id":"p1","name":"Café","sku":"1","currentStatus":"CREATED"}]"""))
        val res = fixture().api.listProducts()

        assertEquals("Café", (res as ApiResult.Ok).value.single().name)
        val req = server.takeRequest()
        assertEquals("Bearer acc-1", req.headers["Authorization"])
        assertEquals("/api/v1/products?limit=500", req.url.encodedPath + "?" + req.url.encodedQuery)
    }

    private fun eventJson(id: String, status: String, at: String) =
        """{"id":"$id","productId":"p1","status":"$status","stage":"ORIGIN","timestamp":"$at","clientEventId":"$id","recordedAt":"$at"}"""

    @Test
    fun `lista paginada segue o X-Next-Cursor ate a ultima pagina`() = runBlocking {
        val page1 = MockResponse.Builder().code(200).addHeader("Content-Type", "application/json").addHeader("X-Next-Cursor", "c-1")
            .body("[" + eventJson("e2", "PICKED_UP", "2026-12-05T12:00:01.000000Z") + "]").build()
        server.enqueue(page1)
        server.enqueue(json(200, "[" + eventJson("e1", "CREATED", "2026-12-05T12:00:00.000000Z") + "]"))
        val res = fixture().api.listEvents("p1")

        assertEquals(listOf("e2", "e1"), (res as ApiResult.Ok).value.map { it.id })
        val reqs = takeAll()
        assertEquals(2, reqs.size)
        assertEquals("limit=500", reqs[0].url.encodedQuery)
        assertEquals("limit=500&cursor=c-1", reqs[1].url.encodedQuery)
    }

    @Test
    fun `falha numa pagina seguinte devolve a falha, nao uma lista pela metade`() = runBlocking {
        server.enqueue(MockResponse.Builder().code(200).addHeader("Content-Type", "application/json").addHeader("X-Next-Cursor", "c-1")
            .body("""[{"id":"p1","name":"Café","sku":"1","currentStatus":"CREATED"}]""").build())
        server.enqueue(json(500, """{"error":{"code":"internal","message":"x"}}"""))
        val res = fixture().api.listProducts()

        assertTrue(res is ApiResult.Failure)
    }

    @Test
    fun `401 renova a sessao uma vez e repete a requisicao`() = runBlocking {
        server.enqueue(json(401, """{"error":{"code":"unauthorized","message":"x"}}"""))
        server.enqueue(json(200, sessionJson("acc-2", "ref-2")))
        server.enqueue(json(200, """{"id":"p1","name":"Café","sku":"1","currentStatus":"CREATED"}"""))
        val f = fixture()

        val res = f.api.getProduct("p1")

        assertTrue(res is ApiResult.Ok)
        val reqs = takeAll()
        assertEquals(listOf("/api/v1/products/p1", "/api/v1/auth/refresh", "/api/v1/products/p1"), reqs.map { it.url.encodedPath })
        assertEquals("Bearer acc-1", reqs[0].headers["Authorization"])
        assertTrue(reqs[1].body!!.utf8().contains("ref-1"))
        assertEquals("Bearer acc-2", reqs[2].headers["Authorization"])
        assertEquals("ref-2", f.store.read()!!.refreshToken) // o refresh é de uso único: o novo substitui o antigo
    }

    @Test
    fun `refresh recusado encerra a sessao e avisa que expirou`() = runBlocking {
        server.enqueue(json(401, """{"error":{"code":"unauthorized","message":"x"}}"""))
        server.enqueue(json(401, """{"error":{"code":"invalid_refresh_token","message":"Sessão expirada"}}"""))
        val f = fixture()

        val res = f.api.getProduct("p1")

        assertEquals(ApiResult.Failure(ApiError.SessionExpired), res)
        assertNull("sessão apagada", f.store.read())
        assertTrue(f.sessions.expired.value)
    }

    @Test
    fun `falha de rede ao renovar NAO derruba a sessao`() = runBlocking {
        server.enqueue(json(401, "{}"))
        server.enqueue(json(503, """{"error":{"code":"internal_error","message":"x"}}"""))
        val f = fixture()

        val res = f.api.getProduct("p1")

        assertEquals(ApiResult.Failure(ApiError.Network), res)
        assertEquals("a sessão continua guardada para tentar depois", "ref-1", f.store.read()!!.refreshToken)
        assertFalse(f.sessions.expired.value)
    }

    @Test
    fun `sem rede o resultado e Network e a sessao fica`() = runBlocking {
        val f = fixture()
        server.close()

        assertEquals(ApiResult.Failure(ApiError.Network), f.api.listProducts())
        assertEquals("ref-1", f.store.read()!!.refreshToken)
    }

    @Test
    fun `access token perto de vencer e renovado antes de usar`() = runBlocking {
        server.enqueue(json(200, sessionJson("acc-2", "ref-2")))
        server.enqueue(json(200, "[]"))
        val f = fixture(initial = stored(expiresInMs = 10_000)) // < 30 s

        assertTrue(f.api.listProducts() is ApiResult.Ok)

        val reqs = takeAll()
        assertEquals(listOf("/api/v1/auth/refresh", "/api/v1/products"), reqs.map { it.url.encodedPath })
        assertEquals("Bearer acc-2", reqs[1].headers["Authorization"])
    }

    @Test
    fun `varias requisicoes com 401 ao mesmo tempo fazem uma unica renovacao`() = runBlocking {
        val refreshes = AtomicInteger()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when {
                request.url.encodedPath == "/api/v1/auth/refresh" -> {
                    refreshes.incrementAndGet()
                    json(200, sessionJson("acc-2", "ref-2"))
                }
                request.headers["Authorization"] == "Bearer acc-2" -> json(200, "[]")
                else -> json(401, "{}")
            }
        }
        val f = fixture()

        val results = (1..8).map { async { f.api.listProducts() } }.awaitAll()

        assertTrue(results.all { it is ApiResult.Ok })
        assertEquals("o refresh é de uso único: duas renovações derrubariam a sessão", 1, refreshes.get())
    }

    @Test
    fun `403 chega como erro HTTP, sem tentar renovar`() = runBlocking {
        server.enqueue(json(403, """{"error":{"code":"forbidden","message":"Acesso negado"}}"""))
        val res = fixture().api.createEvent("p1", CreateEventRequest("STORED", clientEventId = "c1", recordedAt = "2026-12-05T12:00:00Z"))

        assertEquals(ApiResult.Failure(ApiError.Http(403, "forbidden", "Acesso negado")), res)
        assertEquals(1, takeAll().size)
    }

    @Test
    fun `corpo fora do contrato vira InvalidResponse`() = runBlocking {
        server.enqueue(json(200, """{"nome":"sem os campos obrigatórios"}"""))
        assertEquals(ApiResult.Failure(ApiError.InvalidResponse), fixture().api.getProduct("p1"))
        server.enqueue(json(200, "<html>proxy</html>"))
        assertEquals(ApiResult.Failure(ApiError.InvalidResponse), fixture().api.getProduct("p1"))
    }

    @Test
    fun `sem sessao nao chega ao servidor`() = runBlocking {
        val res = fixture(initial = null).api.listProducts()
        assertEquals(ApiResult.Failure(ApiError.SessionExpired), res)
        assertEquals(0, takeAll().size)
    }

    @Test
    fun `verificacao publica nao envia token e mapeia os selos`() = runBlocking {
        server.enqueue(json(200, """{"seal":"TAMPERED","checkedAt":"2026-12-05T12:00:00Z","events":[{"id":"e1","seal":"INTACT","onChainChecked":true},{"id":"e2","seal":"TAMPERED"}]}"""))
        val res = fixture().api.verification("p1") as ApiResult.Ok

        assertEquals(Seal.TAMPERED, res.value.seal)
        assertEquals(listOf(Seal.INTACT, Seal.TAMPERED), res.value.events.map { it.seal })
        assertNull(server.takeRequest().headers["Authorization"])
    }

    @Test
    fun `ficha publica traz empresa, numero, foto e historico, sem token`() = runBlocking {
        server.enqueue(
            json(
                200,
                """{"product":{"id":"p1","name":"Jaqueta X","sku":"JAQX-0007","status":"SOLD","collection":"Inverno","serialNumber":7,"editionSize":50,
                "attributes":[{"name":"Tamanho","value":"G"}],"companyName":"Ateliê Norte","photoUrl":"/api/v1/public/photos/f1"},"seal":"PENDING","checkedAt":"2026-12-05T12:00:00Z",
                "chainId":11155111,"events":[{"id":"e1","status":"SOLD","stage":"DELIVERY","timestamp":"2026-12-05T11:00:00Z","proofHash":"ab","onChainTxHash":null,"seal":"PENDING"}]}""",
            ),
        )
        server.enqueue(json(200, "bytes"))
        server.enqueue(json(404, "{}"))
        val api = fixture().api
        val item = (api.publicItem("p1") as ApiResult.Ok).value

        assertEquals("Ateliê Norte · Inverno", item.fromText())
        assertEquals("tamanho G", item.product.attributesText())
        assertEquals("7 de 50", item.product.numberText())
        assertEquals(listOf(Seal.PENDING), item.report.events.map { it.seal })
        assertEquals("SOLD", item.events.single().status)
        assertEquals("bytes", api.photo(item.photoId!!)?.decodeToString())
        assertNull("foto que sumiu não vira erro", api.photo("outra"))
        assertNull(server.takeRequest().headers["Authorization"])
        assertEquals("/api/v1/public/photos/f1", server.takeRequest().url.encodedPath)
    }

    @Test
    fun `servidor anterior sem os campos novos ainda abre a ficha publica`() = runBlocking {
        server.enqueue(json(200, """{"product":{"id":"p1","name":"Café","sku":"C1","status":"CREATED"},"seal":"NONE","checkedAt":"2026-12-05T12:00:00Z","events":[]}"""))
        val item = (fixture().api.publicItem("p1") as ApiResult.Ok).value
        assertEquals("", item.fromText())
        assertNull(item.photoId)
    }

    @Test
    fun `status da blockchain e mapeado, com bloco nulo quando a rede nao responde`() = runBlocking {
        server.enqueue(json(200, """{"enabled":true,"reachable":true,"contractVerified":true,"currentBlock":7812450,"totalProofs":12,"registeredProofs":10,"pendingProofs":2,"registrationFailures":1,"chainId":11155111}"""))
        server.enqueue(json(200, """{"enabled":true,"reachable":false,"contractVerified":false,"currentBlock":null,"totalProofs":3,"registeredProofs":0,"pendingProofs":3,"registrationFailures":5}"""))
        val f = fixture()

        val up = (f.api.blockchainStatus() as ApiResult.Ok).value
        assertEquals(7_812_450L, up.currentBlock)
        assertEquals(listOf(12L, 10L, 2L, 1L), listOf(up.totalProofs, up.registeredProofs, up.pendingProofs, up.registrationFailures))

        val down = (f.api.blockchainStatus() as ApiResult.Ok).value
        assertEquals(null, down.currentBlock)
        assertEquals("servidor que não informa a rede", listOf(11_155_111L, null), listOf(up.chainId, down.chainId))
        assertFalse(down.reachable)
        assertEquals("/api/v1/blockchain/status", server.takeRequest().url.encodedPath)
        assertEquals("Bearer acc-1", server.takeRequest().headers["Authorization"])
    }

    @Test
    fun `SKU com espaco e barra e codificado no caminho`() = runBlocking {
        server.enqueue(json(404, """{"error":{"code":"not_found","message":"produto não encontrado"}}"""))
        val res = fixture().api.lookupSku("78 91/2")

        assertEquals(ApiError.Http(404, "not_found", "produto não encontrado"), (res as ApiResult.Failure).error)
        assertEquals("/api/v1/lookup/sku/78%2091%2F2", server.takeRequest().url.encodedPath)
    }

    @Test
    fun `logout apaga a sessao mesmo sem rede`() = runBlocking {
        val f = fixture()
        server.close()

        f.sessions.logout()

        assertNull(f.store.read())
        assertFalse("sair por conta própria não é 'sessão expirada'", f.sessions.expired.value)
    }

    @Test
    fun `login entrega o usuario ao gancho ANTES de gravar a sessao`() = runBlocking {
        server.enqueue(json(200, sessionJson("acc-9", "ref-9")))
        val store = InMemorySessionStore(null)
        var seen: Pair<String, StoredSession?>? = null
        val http = HttpExecutor(OkHttpClient(), server.url("/"))
        val sessions = SessionManager(AuthApi(http, json), store, beforeSessionStart = { id -> seen = id to store.read() }) { nowMs }

        assertEquals(ApiResult.Ok(Unit), sessions.login("op@tracknode.example", "senha-longa-1234"))

        assertEquals("u1", seen!!.first)
        assertNull("sem token guardado, a fila não envia nada do usuário anterior", seen!!.second)
        assertEquals("acc-9", store.read()!!.accessToken)
    }

    @Test
    fun `fila de outra conta no aparelho segura o login ate a pessoa confirmar`() = runBlocking {
        server.enqueue(json(200, sessionJson("acc-9", "ref-9")))
        server.enqueue(MockResponse.Builder().code(204).build()) // logout da sessão recém-aberta
        server.enqueue(json(200, sessionJson("acc-10", "ref-10")))
        val store = InMemorySessionStore(null)
        var claimed: String? = null
        val http = HttpExecutor(OkHttpClient(), server.url("/"))
        val sessions = SessionManager(
            AuthApi(http, json), store,
            othersQueued = { id -> if (id == "u1") 3 else 0 },
            beforeSessionStart = { id -> claimed = id },
        ) { nowMs }

        assertEquals(ApiResult.Failure(ApiError.OtherUserQueue(3)), sessions.login("op@tracknode.example", "senha-longa-1234"))
        assertNull("sem confirmação, nada é apagado", claimed)
        assertNull("nem a sessão é gravada", store.read())
        assertEquals("/api/v1/auth/login", server.takeRequest().url.encodedPath)
        val logout = server.takeRequest()
        assertEquals("a sessão aberta no servidor é encerrada", "/api/v1/auth/logout", logout.url.encodedPath)
        assertTrue("é a sessão recém-aberta", logout.body?.utf8()?.contains("ref-9") == true)

        assertEquals(ApiResult.Ok(Unit), sessions.login("op@tracknode.example", "senha-longa-1234", discardOthersQueue = true))
        assertEquals("u1", claimed)
        assertEquals("acc-10", store.read()!!.accessToken)
    }

    @Test
    fun `logout durante um refresh em andamento nao ressuscita a sessao`() = runBlocking {
        val refreshArrived = CountDownLatch(1)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.url.encodedPath) {
                "/api/v1/auth/refresh" -> {
                    refreshArrived.countDown()
                    Thread.sleep(300) // a resposta do refresh chega DEPOIS do toque em "Sair"
                    json(200, sessionJson("acc-2", "ref-2"))
                }
                else -> MockResponse.Builder().code(204).build()
            }
        }
        val f = fixture()

        val refresh = async(Dispatchers.IO) { f.sessions.refreshAfter401("acc-1") }
        assertTrue(refreshArrived.await(5, TimeUnit.SECONDS))
        f.sessions.logout()
        refresh.await()

        assertNull("saiu da conta: a sessão renovada não pode ser gravada depois", f.store.read())
    }

    @Test
    fun `logout avisa o servidor para revogar o refresh`() = runBlocking {
        server.enqueue(MockResponse.Builder().code(204).build())
        val f = fixture()

        f.sessions.logout()

        val req = server.takeRequest()
        assertEquals("/api/v1/auth/logout", req.url.encodedPath)
        assertTrue(req.body!!.utf8().contains("ref-1"))
        assertNull(f.store.read())
    }
}
