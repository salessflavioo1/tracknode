package com.tracknode.app.ui

import com.tracknode.app.data.api.ApiError
import com.tracknode.app.domain.Role
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class UiLogicTest {
    @Test
    fun `cada falha tem um texto em portugues sem detalhe tecnico`() {
        assertEquals("Sem conexão com o servidor.", ApiError.Network.toMessage())
        assertEquals("Sessão expirada. Entre de novo.", ApiError.SessionExpired.toMessage())
        assertEquals("E-mail ou senha incorretos", ApiError.Http(401, "invalid_credentials", "x").toMessage())
        assertEquals("Não foi possível guardar a sessão com segurança neste aparelho.", ApiError.Storage.toMessage())
        assertEquals("Acesso negado", ApiError.Http(403, "forbidden", "qualquer coisa do servidor").toMessage())
        assertEquals("Muitas tentativas. Aguarde um pouco e tente de novo.", ApiError.Http(429, "rate_limited", "x").toMessage())
        assertEquals("produto não encontrado", ApiError.Http(404, "not_found", "produto não encontrado").toMessage())
        assertEquals("SKU já cadastrado", ApiError.Http(409, "sku_conflict", "SKU já cadastrado").toMessage())
    }

    @Test
    fun `erro do servidor nao vaza a mensagem interna`() {
        val msg = ApiError.Http(500, "internal_error", "pq: connection refused 10.0.0.5").toMessage()
        assertFalse(msg.contains("10.0.0.5"))
        assertEquals(msg, ApiError.Http(503, null, "").toMessage())
    }

    @Test
    fun `login so habilita com e-mail e senha e fora de uma tentativa em curso`() {
        assertFalse(LoginState().canSubmit)
        assertFalse(LoginState(email = "a@b.example").canSubmit)
        assertFalse(LoginState(email = "  ", password = "x").canSubmit)
        assertTrue(LoginState(email = "a@b.example", password = "x").canSubmit)
        assertFalse(LoginState(email = "a@b.example", password = "x", loading = true).canSubmit)
    }

    @Test
    fun `produto exige nome e SKU`() {
        assertFalse(NewProductState(name = "Café").canSubmit)
        assertFalse(NewProductState(sku = "1").canSubmit)
        assertFalse(NewProductState(name = " ", sku = "1").canSubmit)
        assertTrue(NewProductState(name = "Café", sku = "1").canSubmit)
        assertFalse(NewProductState(name = "Café", sku = "1", saving = true).canSubmit)
    }

    @Test
    fun `evento exige um status e nao dispara duas vezes`() {
        assertFalse(NewEventState().canSubmit)
        assertTrue(NewEventState(status = "STORED").canSubmit)
        assertFalse(NewEventState(status = "STORED", saving = true).canSubmit)
    }

    @Test
    fun `senha de usuario tem o minimo do servidor`() {
        val ok = UsersState(email = "a@b.example", password = "x".repeat(12))
        assertTrue(ok.canCreate)
        assertFalse(ok.copy(password = "x".repeat(11)).canCreate)
        assertFalse(ok.copy(email = " ").canCreate)
        assertFalse(ok.copy(saving = true).canCreate)
        assertEquals(12, UsersState.MIN_PASSWORD)
        assertEquals(Role.OPERATOR, UsersState().role) // padrão de menor risco para quem cria
    }
}
