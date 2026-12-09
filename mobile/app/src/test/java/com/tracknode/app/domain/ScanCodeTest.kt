package com.tracknode.app.domain

import org.junit.Assert.assertEquals
import org.junit.Test

class ScanCodeTest {
    private val id = "11111111-1111-4111-a111-111111111111"

    @Test
    fun `uuid puro abre o produto, em minusculas`() {
        assertEquals(ScannedCode.ProductId(id), parseScannedCode(id))
        assertEquals(ScannedCode.ProductId(id), parseScannedCode("  ${id.uppercase()}  "))
    }

    @Test
    fun `endereco impresso no QR abre o produto`() {
        listOf(
            "https://hml.tracknode.example/v/$id",
            "https://hml.tracknode.example/v/$id/",
            "http://10.0.2.2:8080/v/$id",
            "https://tracknode.example/app/v/$id?utm=qr",
            "https://tracknode.example/v/${id.uppercase()}#topo",
        ).forEach { assertEquals(it, ScannedCode.ProductId(id), parseScannedCode(it)) }
    }

    @Test
    fun `codigo de barras e SKU digitado viram busca por SKU`() {
        assertEquals(ScannedCode.Sku("7891000200014"), parseScannedCode("7891000200014"))
        assertEquals(ScannedCode.Sku("ABC-1"), parseScannedCode(" ABC-1 "))
    }

    @Test
    fun `QR de outro lugar nao e tratado como produto`() {
        // "Outro QR" do protótipo: vira busca por SKU, que o servidor responde com "Código não reconhecido".
        assertEquals(ScannedCode.Sku("https://example.com/promocao-natal"), parseScannedCode("https://example.com/promocao-natal"))
        assertEquals(ScannedCode.Sku("https://x.example/v/123"), parseScannedCode("https://x.example/v/123"))
        assertEquals(ScannedCode.Sku("https://x.example/w/$id"), parseScannedCode("https://x.example/w/$id"))
    }

    @Test
    fun `vazio e so espacos`() {
        assertEquals(ScannedCode.Empty, parseScannedCode(""))
        assertEquals(ScannedCode.Empty, parseScannedCode("   \n"))
    }
}
