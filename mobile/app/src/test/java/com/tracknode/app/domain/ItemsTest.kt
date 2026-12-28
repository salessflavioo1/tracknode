package com.tracknode.app.domain

import org.junit.Assert.assertEquals
import org.junit.Test

class ItemsTest {
    private val jacket = Product(
        "a", "Jaqueta X", "JAQX-0022", null, null, null, "IN_WAREHOUSE",
        collection = "Verão 2027", serialNumber = 22, editionSize = 50, attributes = listOf(Attribute("Tecido", "Sarja"), Attribute("Tamanho", "M")), lastStatus = "STORED",
    )
    private val coffee = Product("b", "Café", "789", null, "Lote Teste3", null, "CREATED")
    private val all = listOf(jacket, coffee)

    @Test
    fun `busca parte do codigo, modelo, colecao ou lote, sem diferenciar maiuscula nem acento`() {
        assertEquals(listOf(jacket), all.search("jaqx-00"))
        assertEquals(listOf(jacket), all.search(" VERAO "))
        assertEquals(listOf(coffee), all.search("cafe"))
        assertEquals(listOf(coffee), all.search("teste3"))
        assertEquals(emptyList<Product>(), all.search("inexistente"))
        assertEquals(all, all.search("  "))
    }

    @Test
    fun `numero e detalhes so nos itens numerados`() {
        assertEquals("Jaqueta X  22/50", jacket.shortTitle())
        assertEquals("Verão 2027, tamanho M", jacket.subtitle())
        assertEquals("Verão 2027, tecido Sarja, tamanho M", jacket.fullDetails())
        assertEquals("22 de 50", jacket.numberText())
        assertEquals("22", jacket.copy(editionSize = null).numberText())
        assertEquals("JAQX-0022 · 22 de 50", jacket.skuAndLot())
        assertEquals("Café", coffee.shortTitle())
        assertEquals("789 · Lote Lote Teste3", coffee.subtitle())
    }

    @Test
    fun `etapas da empresa com os nomes dela, sempre com devolvido e cancelado`() {
        val company = Company("Peça", "Peças", listOf(Step("SOLD", "Vendida"), Step("STORED", "No ateliê")))
        assertEquals("na ordem da cadeia", listOf("STORED", "SOLD", "RETURNED", "CANCELLED"), company.offeredStages)
        assertEquals("a posse não é etapa da equipe", EVENT_STATUS_LABEL.keys - setOf("CREATED", "CLAIMED", "TRANSFERRED"), Company.DEFAULT.offeredStages.toSet())
        assertEquals("No ateliê", company.stageOf(jacket))
        assertEquals("Em trânsito", company.stageLabel("IN_TRANSIT"))
        assertEquals("sem a última etapa vale o status geral", "Em armazém", company.stageOf(jacket.copy(lastStatus = null)))
    }
}
