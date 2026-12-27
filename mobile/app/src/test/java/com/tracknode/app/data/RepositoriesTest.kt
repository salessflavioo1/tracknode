package com.tracknode.app.data

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.HttpExecutor
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.repo.CompanyCache
import com.tracknode.app.data.repo.CompanyRepository
import com.tracknode.app.data.repo.EventRepository
import com.tracknode.app.data.repo.OutboxOutcome
import com.tracknode.app.data.repo.OutboxProcessor
import com.tracknode.app.data.repo.ProductRepository
import com.tracknode.app.data.repo.RegisterResult
import com.tracknode.app.data.session.SessionManager
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.NewEvent
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.Step
import com.tracknode.app.domain.User
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.OkHttpClient
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.time.Instant
import java.util.concurrent.TimeUnit

class RepositoriesTest {
    private lateinit var server: MockWebServer
    private val json = Json { ignoreUnknownKeys = true }
    private val products = FakeProductDao()
    private val events = FakeEventDao()
    private val outbox = FakeOutboxDao()
    private lateinit var api: TrackNodeApi
    private var scheduled = 0

    @Before
    fun setUp() {
        server = MockWebServer().also { it.start() }
        val http = HttpExecutor(OkHttpClient(), server.url("/"))
        val now = Instant.parse("2026-12-05T12:00:00Z").toEpochMilli()
        val store = InMemorySessionStore(StoredSession("acc", now + 600_000, "ref", User("u1", "op@x.example", Role.OPERATOR, true)))
        api = TrackNodeApi(http, SessionManager(AuthApi(http, json), store) { now }, json)
    }

    @After
    fun tearDown() {
        runCatching { server.close() }
    }

    private fun ok(body: String) = MockResponse.Builder().code(200).body(body).build()
    private fun status(code: Int, body: String = "{}") = MockResponse.Builder().code(code).body(body).build()
    private fun productJson(id: String, lot: String = "L1") = """{"id":"$id","name":"Produto $id","sku":"sku-$id","lotCode":"$lot","currentStatus":"CREATED"}"""
    private fun eventJson(id: String, ts: String) = """{"id":"$id","productId":"p1","status":"STORED","stage":"RECEIPT","timestamp":"$ts","clientEventId":"c-$id","recordedAt":"$ts","transactionHash":"${"a".repeat(64)}"}"""

    private fun eventRepo(newId: () -> String = { "client-1" }) =
        EventRepository(api, outbox, { scheduled++ }, newId, { "2026-12-05T12:00:00Z" })

    private fun productRepo() = ProductRepository(api, products, events, outbox)

    private fun newEvent(location: String = " CD São Luís ", description: String = "") =
        NewEvent("p1", "STORED", location, description, latitude = -2.5307, longitude = -44.3068, accuracyMeters = 12.6)

    @Test
    fun `cadastro ja baixado abre sem ir ao servidor, e o que falta vem dele`() = runBlocking {
        server.enqueue(ok("[${productJson("p1")}]"))
        productRepo().list()
        assertEquals("Produto p1", (productRepo().product("p1") as ApiResult.Ok).value.name)
        assertEquals("só a lista foi ao servidor", 1, server.requestCount)

        server.enqueue(ok(productJson("p2")))
        assertEquals("Produto p2", (productRepo().product("p2") as ApiResult.Ok).value.name)
        server.enqueue(status(404))
        assertTrue(productRepo().product("p3") is ApiResult.Failure)
    }

    // ---------------- registrar evento ----------------

    @Test
    fun `com rede o evento vai direto, com o clientEventId gerado no aparelho`() = runBlocking {
        server.enqueue(MockResponse.Builder().code(201).body(eventJson("e1", "2026-12-05T12:00:00Z")).build())

        val res = eventRepo().register(newEvent())

        assertTrue(res is RegisterResult.Sent)
        assertTrue("nada fica na fila", outbox.rows.isEmpty())
        val body = server.takeRequest().body!!.utf8()
        assertTrue(body, body.contains("\"clientEventId\":\"client-1\""))
        assertTrue(body, body.contains("\"location\":\"CD São Luís\"")) // aparado
        assertFalse("texto vazio não é enviado", body.contains("\"description\""))
        assertEquals(0, scheduled)
    }

    @Test
    fun `sem rede o evento vai para a fila com o MESMO clientEventId e agenda o envio`() = runBlocking {
        server.close()

        val res = eventRepo().register(newEvent())

        assertEquals(RegisterResult.Queued, res)
        val queued = outbox.rows.getValue("client-1")
        assertEquals("p1", queued.productId)
        assertEquals("CD São Luís", queued.location)
        assertNull(queued.description)
        assertEquals(-2.5307, queued.latitude!!, 0.0)
        assertEquals("2026-12-05T12:00:00Z", queued.recordedAt)
        assertNull(queued.rejection)
        assertEquals(1, scheduled)
    }

    @Test
    fun `recusa do servidor nao vai para a fila`() = runBlocking {
        for (code in listOf(403, 404, 422)) {
            server.enqueue(status(code, """{"error":{"code":"x","message":"recusado $code"}}"""))
            val res = eventRepo { "c$code" }.register(newEvent())
            assertEquals(RegisterResult.Failed(ApiError.Http(code, "x", "recusado $code")), res)
        }
        assertTrue("falharia igual para sempre", outbox.rows.isEmpty())
        assertEquals(0, scheduled)
    }

    @Test
    fun `5xx, 408, 429 ou resposta ilegivel vai para a fila com o MESMO clientEventId, sem duplicar no novo toque`() = runBlocking {
        val responses = listOf(status(500), status(502), status(503), status(408), status(429), status(201, "<html>portal</html>"))
        for ((i, response) in responses.withIndex()) {
            server.enqueue(response)
            val res = eventRepo { "c$i" }.register(newEvent())
            assertEquals("resposta ${response.code}", RegisterResult.Queued, res)
        }
        assertEquals(responses.indices.map { "c$it" }.toSet(), outbox.rows.keys)
        assertEquals(responses.size, scheduled)
    }

    @Test
    fun `sair apaga do aparelho o cache e a fila de quem saiu`() = runBlocking {
        server.enqueue(ok(productJson("p1")))
        server.enqueue(ok("[${eventJson("e1", "2026-12-05T11:00:00Z")}]"))
        assertTrue(productRepo().detail("p1") is ApiResult.Ok)
        outbox.insert(queued("c1"))
        assertTrue(products.rows.isNotEmpty() && events.rows.isNotEmpty() && events.synced.isNotEmpty())

        productRepo().wipeLocalData()

        assertTrue(products.rows.isEmpty())
        assertTrue(events.rows.isEmpty())
        assertTrue("a linha do tempo deixa de contar como baixada", events.synced.isEmpty())
        assertTrue(outbox.rows.isEmpty())
    }

    @Test
    fun `a mesma etapa em varios itens vira um evento por item na fila, cada um com o seu clientEventId`() = runBlocking {
        var n = 0
        val repo = eventRepo { "c${++n}" }
        assertEquals(RegisterResult.Queued, repo.registerMany(listOf("p1", "p2", "p3").map { newEvent().copy(productId = it) }))

        assertEquals(listOf("c1" to "p1", "c2" to "p2", "c3" to "p3"), outbox.rows.values.map { it.clientEventId to it.productId })
        assertEquals("a mesma hora de registro", 1, outbox.rows.values.map { it.recordedAt }.toSet().size)
        assertEquals(1, scheduled)
        assertEquals("quem envia é a fila", 0, server.requestCount)
        assertEquals(1, repo.registrations.value)
    }

    @Test
    fun `evento novo de um item com outro na fila entra atras dele, em vez de passar na frente`() = runBlocking {
        outbox.insert(queued("c0"))
        assertEquals(RegisterResult.Queued, eventRepo().register(newEvent()))
        assertEquals(listOf("c0", "client-1"), outbox.rows.keys.toList())
        assertEquals(0, server.requestCount)

        // recusado não segura ninguém: não será reenviado
        outbox.clear()
        outbox.insert(queued("c0").copy(rejection = "fora de ordem"))
        server.enqueue(status(201, eventJson("e1", "2026-12-05T12:00:00Z")))
        assertTrue(eventRepo().register(newEvent()) is RegisterResult.Sent)
    }

    @Test
    fun `voltar da tela no meio do envio nao perde o evento`() = runBlocking {
        server.enqueue(MockResponse.Builder().code(201).body(eventJson("e1", "2026-12-05T12:00:00Z")).headersDelay(5, TimeUnit.SECONDS).build())
        val sending = launch(Dispatchers.IO) { eventRepo().register(newEvent()) }
        server.takeRequest() // já saiu do aparelho
        sending.cancelAndJoin()

        assertEquals("fica na fila com o mesmo clientEventId", listOf("client-1"), outbox.sendable().map { it.clientEventId })
        assertEquals(1, scheduled)
    }

    @Test
    fun `evento apagado durante a rodada nao e enviado depois, com a conta de outra pessoa`() = runBlocking {
        val wiping = object : com.tracknode.app.data.db.OutboxDao by outbox {
            override suspend fun delete(clientEventId: String) = outbox.clear() // a conta saiu enquanto o primeiro ia
        }
        listOf("c1", "c2").forEach { outbox.insert(queued(it)) }
        repeat(2) { server.enqueue(status(201, eventJson("e$it", "2026-12-05T12:00:00Z"))) }

        assertEquals(OutboxOutcome.Drained, OutboxProcessor(api, wiping).drain())
        assertEquals(1, server.requestCount)
    }

    // ---------------- esvaziar a fila ----------------

    private fun queued(id: String, product: String = "p1") =
        OutboxEntity(id, product, "STORED", "Local", null, null, null, null, "2026-12-05T12:00:00Z", null)

    @Test
    fun `a fila e enviada em ordem, com os mesmos clientEventId, e esvaziada`() = runBlocking {
        listOf("c1", "c2", "c3").forEach { outbox.insert(queued(it)) }
        repeat(3) { server.enqueue(status(201, eventJson("e$it", "2026-12-05T12:00:00Z"))) }

        assertEquals(OutboxOutcome.Drained, OutboxProcessor(api, outbox).drain())

        assertTrue(outbox.rows.isEmpty())
        val sent = (1..3).map { server.takeRequest(100, TimeUnit.MILLISECONDS)!!.body!!.utf8() }
        assertEquals(listOf("c1", "c2", "c3"), sent.map { Regex("\"clientEventId\":\"(\\w+)\"").find(it)!!.groupValues[1] })
    }

    @Test
    fun `item recusado fica visivel como nao enviado e a fila segue`() = runBlocking {
        listOf("c1", "c2").forEach { outbox.insert(queued(it)) }
        server.enqueue(status(403, """{"error":{"code":"forbidden","message":"Acesso negado"}}"""))
        server.enqueue(status(201, eventJson("e2", "2026-12-05T12:00:00Z")))

        assertEquals(OutboxOutcome.Drained, OutboxProcessor(api, outbox).drain())

        assertEquals("Acesso negado", outbox.rows.getValue("c1").rejection)
        assertNull("o c2 foi enviado", outbox.rows["c2"])

        // o recusado não é reenviado a cada rodada
        assertEquals(OutboxOutcome.Drained, OutboxProcessor(api, outbox).drain())
        assertEquals(2, server.requestCount)
    }

    @Test
    fun `falha de rede ou 5xx mantem tudo e pede nova tentativa`() = runBlocking {
        listOf("c1", "c2").forEach { outbox.insert(queued(it)) }
        server.enqueue(status(503))

        assertEquals(OutboxOutcome.RetryLater, OutboxProcessor(api, outbox).drain())
        assertEquals("ordem preservada: o c2 não passa na frente", 1, server.requestCount)
        assertEquals(setOf("c1", "c2"), outbox.rows.keys)

        server.close()
        assertEquals(OutboxOutcome.RetryLater, OutboxProcessor(api, outbox).drain())
        assertEquals(setOf("c1", "c2"), outbox.rows.keys)
    }

    @Test
    fun `sessao expirada para a fila ate o proximo login`() = runBlocking {
        outbox.insert(queued("c1"))
        server.enqueue(status(401))
        server.enqueue(status(401, """{"error":{"code":"invalid_refresh_token","message":"x"}}"""))

        assertEquals(OutboxOutcome.NeedsLogin, OutboxProcessor(api, outbox).drain())
        assertEquals(setOf("c1"), outbox.rows.keys)
    }

    // ---------------- lista e detalhe (cache) ----------------

    @Test
    fun `lista com rede grava no cache e sem rede mostra o cache marcado como offline`() = runBlocking {
        server.enqueue(ok("[${productJson("p1")},${productJson("p2", "L2")}]"))
        val repo = productRepo()

        val online = (repo.list() as ApiResult.Ok).value
        assertEquals(listOf("p1", "p2"), online.items.map { it.id })
        assertFalse(online.offline)

        server.close()
        val offline = (repo.list() as ApiResult.Ok).value
        assertEquals("a ordem do servidor é preservada", listOf("p1", "p2"), offline.items.map { it.id })
        assertTrue(offline.offline)
    }

    @Test
    fun `item numerado guarda numero, colecao, atributos e ultima etapa para uso sem rede`() = runBlocking {
        server.enqueue(ok("""[{"id":"p1","name":"Jaqueta X","sku":"JAQX-0022","currentStatus":"IN_WAREHOUSE","collection":"Inverno 2027","serialNumber":22,"editionSize":50,
            "attributes":[{"name":"Tamanho","value":"M"}],"lastEvent":{"status":"STORED","location":null,"timestamp":"2026-12-05T12:00:00Z","onChainTxHash":null}}]"""))
        val online = (productRepo().list() as ApiResult.Ok).value.items.single()
        assertEquals(22, online.serialNumber)
        assertEquals("STORED", online.lastStatus)
        server.close()
        assertEquals(online, (productRepo().list() as ApiResult.Ok).value.items.single())
    }

    // ---------------- empresa ----------------

    private class MemoryCache(var text: String? = null) : CompanyCache {
        override fun read() = text
        override fun write(value: String?) {
            text = value
        }
    }

    @Test
    fun `nomes da empresa ficam no aparelho, sobrevivem sem rede e somem ao sair`() = runBlocking {
        val cache = MemoryCache()
        server.enqueue(ok("""{"id":"c","itemLabel":"Peça","itemLabelPlural":"Peças","steps":[{"status":"STORED","label":"No ateliê"}]}"""))
        val repo = CompanyRepository(api, cache, json)
        assertEquals(Company.DEFAULT, repo.company.value)
        repo.refresh()
        assertEquals(Company("Peça", "Peças", listOf(Step("STORED", "No ateliê"))), repo.company.value)

        server.enqueue(status(500))
        repo.refresh()
        assertEquals("falha mantém o que já se sabe", "Peças", repo.company.value.itemLabelPlural)
        assertEquals("app reaberto", repo.company.value, CompanyRepository(api, cache, json).company.value)

        repo.clear()
        assertEquals(Company.DEFAULT, repo.company.value)
        assertNull(cache.text)
    }

    @Test
    fun `servidor sem o plural e cache ilegivel caem no padrao`() = runBlocking {
        server.enqueue(ok("""{"id":"c","itemLabel":"Peça","steps":[]}"""))
        val repo = CompanyRepository(api, MemoryCache("{quebrado"), json)
        repo.refresh()
        assertEquals(Company("Peça", "Itens", emptyList()), repo.company.value)
    }

    @Test
    fun `sem rede e sem nada guardado e erro, nao lista vazia`() = runBlocking {
        server.close()
        assertEquals(ApiResult.Failure(ApiError.Network), productRepo().list())
    }

    @Test
    fun `detalhe com rede grava produto e linha do tempo e sem rede mostra do cache`() = runBlocking {
        server.enqueue(ok(productJson("p1")))
        server.enqueue(ok("[${eventJson("e2", "2026-12-05T10:00:00Z")},${eventJson("e1", "2026-12-04T10:00:00Z")}]"))
        val repo = productRepo()
        assertFalse((repo.detail("p1") as ApiResult.Ok).value.fromCache)

        server.close()
        val cached = (repo.detail("p1") as ApiResult.Ok).value
        assertTrue(cached.fromCache)
        assertFalse(cached.eventsUnknown)
        assertEquals("mais recente primeiro", listOf("e2", "e1"), cached.events.map { it.id })
        assertEquals("a prova gravada acompanha o evento", "a".repeat(64), cached.events.first().proofHash)
    }

    @Test
    fun `atualizar a lista NAO apaga o aviso de que a linha do tempo ja foi baixada`() = runBlocking {
        // regressão: a lista regrava as linhas de produtos por inteiro
        server.enqueue(ok(productJson("p1")))
        server.enqueue(ok("[]")) // linha do tempo vazia, mas baixada
        server.enqueue(ok("[${productJson("p1")}]")) // lista atualizada depois
        val repo = productRepo()
        repo.detail("p1")
        repo.list()

        server.close()
        val offline = (repo.detail("p1") as ApiResult.Ok).value
        assertFalse("não pode afirmar 'desconhecido' depois de já ter baixado", offline.eventsUnknown)
        assertTrue(offline.events.isEmpty())
    }

    @Test
    fun `produto so visto na lista, sem rede, diz que a linha do tempo e desconhecida`() = runBlocking {
        server.enqueue(ok("[${productJson("p1")}]"))
        val repo = productRepo()
        repo.list()

        server.close()
        val d = (repo.detail("p1") as ApiResult.Ok).value
        assertTrue(d.eventsUnknown)
        assertTrue(d.events.isEmpty())
        assertTrue(d.fromCache)
    }

    @Test
    fun `detalhe de produto nunca visto, sem rede, e erro`() = runBlocking {
        server.close()
        assertEquals(ApiResult.Failure(ApiError.Network), productRepo().detail("p9"))
    }

    @Test
    fun `404 no detalhe nao e confundido com falta de rede`() = runBlocking {
        server.enqueue(status(404, """{"error":{"code":"not_found","message":"produto não encontrado"}}"""))
        val res = productRepo().detail("p9") as ApiResult.Failure
        assertEquals(404, (res.error as ApiError.Http).status)
    }

    @Test
    fun `eventos pendentes aparecem no detalhe, inclusive os recusados`() = runBlocking {
        outbox.insert(queued("c1"))
        outbox.insert(queued("c2").copy(rejection = "Acesso negado"))
        server.enqueue(ok(productJson("p1")))
        server.enqueue(ok("[]"))

        val d = (productRepo().detail("p1") as ApiResult.Ok).value

        assertEquals(listOf("c1", "c2"), d.pending.map { it.clientEventId })
        assertNull(d.pending[0].rejection)
        assertNotNull(d.pending[1].rejection)
    }

    @Test
    fun `sair da conta apaga cache e fila do aparelho`() = runBlocking {
        server.enqueue(ok(productJson("p1")))
        server.enqueue(ok("[${eventJson("e1", "2026-12-05T10:00:00Z")}]"))
        val repo = productRepo()
        repo.detail("p1")
        outbox.insert(queued("c1"))

        repo.wipeLocalData()

        assertTrue(products.rows.isEmpty() && events.rows.isEmpty() && outbox.rows.isEmpty() && events.synced.isEmpty())
    }
}
