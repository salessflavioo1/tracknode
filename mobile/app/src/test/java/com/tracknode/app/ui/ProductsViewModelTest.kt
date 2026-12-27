package com.tracknode.app.ui

import com.tracknode.app.data.db.OutboxEntity
import com.tracknode.app.data.db.ProductEntity
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.NewEvent
import com.tracknode.app.ui.products.registerLabel
import com.tracknode.app.ui.products.targetText
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.flow.first
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/** Sem rede de propósito: lista, busca e seleção trabalham com o que está no aparelho. */
@OptIn(ExperimentalCoroutinesApi::class)
class ProductsViewModelTest {
    private val deps = TestDeps()
    private fun id(n: Int) = "0000000$n-1111-4111-a111-111111111111"
    private fun qr(n: Int) = "https://verificar.tracknode.example/v/${id(n)}"

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        (1..4).forEach { deps.productDao.rows[id(it)] = ProductEntity(id(it), "Jaqueta", "JAQ-$it", null, null, null, "CREATED", it.toLong(), serialNumber = it, editionSize = 4) }
    }

    @After
    fun tearDown() = Dispatchers.resetMain()

    private fun loaded() = ProductsViewModel(deps, Dispatchers.Unconfined).also { vm -> runBlocking { withTimeout(5_000) { vm.found.first { it.size == 4 } } } }

    @Test
    fun `busca filtra enquanto se digita`() {
        val vm = loaded()
        vm.onQuery("jaq-3")
        assertEquals(listOf(id(3)), vm.found.value.map { it.id })
    }

    @Test
    fun `tocar marca e desmarca, e escanear em sequencia soma sem repetir`() {
        val vm = loaded()
        vm.startSelection()
        vm.toggle(vm.found.value[0])
        vm.toggle(vm.found.value[1])
        vm.toggle(vm.found.value[0])
        assertEquals(setOf(id(2)), vm.selection.value!!.ids)

        vm.onScan(qr(3), nowMs = 0)
        assertEquals("a câmera fechada não lê nada", setOf(id(2)), vm.selection.value!!.ids)

        vm.toggleScanner()
        var beeps = 0
        vm.onScan(qr(3), nowMs = 0) { beeps++ }
        vm.onScan(qr(3), nowMs = 2_000) { beeps++ }
        vm.onScan(qr(3), nowMs = 4_500) { beeps++ } // o código continua na frente da câmera
        assertEquals("Jaqueta  3/4 entrou na seleção.", vm.selection.value!!.notice)
        vm.onScan("JAQ-4", nowMs = 5_000) { beeps++ }
        vm.onScan(qr(3), nowMs = 5_500) { beeps++ }
        assertEquals("Jaqueta  3/4 já está na seleção.", vm.selection.value!!.notice)
        assertEquals("o último lido aparece primeiro", listOf(id(4), id(3), id(2)), vm.selection.value!!.items.map { it.id })
        assertEquals(2, beeps)
    }

    @Test
    fun `registrar encerra a selecao e a fila aparece no item`() = runBlocking {
        val vm = loaded()
        vm.startSelection(vm.found.value[0])
        deps.events.registerMany(listOf(1, 2).map { NewEvent(id(it), "SOLD", "", "", null, null, null) })
        assertNull(vm.selection.value)
        assertEquals(mapOf(id(1) to QueueMark("SOLD", false), id(2) to QueueMark("SOLD", false)), vm.queue.value)

        val sent = deps.outboxDao.rows.values.first { it.productId == id(1) }
        deps.outboxDao.reject(sent.clientEventId, "fora de ordem")
        assertTrue(vm.queue.value.getValue(id(1)).rejected)
        assertEquals(1, deps.scheduled)
    }

    @Test
    fun `tela de registro diz de qual item se trata e registra em todos`() = runBlocking {
        val one = NewEventViewModel(deps, listOf(id(2)))
        assertEquals("Jaqueta, 2 de 4. Agora: Criado.", targetText(one.target.value, Company.DEFAULT))
        assertEquals("Registrar: Vendido", registerLabel(one.target.value, "Vendido"))

        val many = NewEventViewModel(deps, listOf(id(1), id(2), id(3)))
        assertEquals("A mesma etapa para 3 itens.", targetText(many.target.value, Company.DEFAULT))
        assertEquals("Registrar em 3 itens: Vendido", registerLabel(many.target.value, "Vendido"))
        many.edit { it.copy(status = "SOLD") }
        many.submit(null)
        assertEquals(EventDone.Queued, many.done.value)
        assertEquals(listOf(id(1), id(2), id(3)), deps.outboxDao.rows.values.map(OutboxEntity::productId))
    }
}
