package com.tracknode.app.ui

import com.tracknode.app.data.api.ApiError

/** Texto de cada falha em português. Nunca mostra detalhe técnico ao operador. */
fun ApiError.toMessage(): String = when (this) {
    ApiError.Network -> "Sem conexão com o servidor."
    ApiError.SessionExpired -> "Sessão expirada. Entre de novo."
    ApiError.InvalidResponse -> "O servidor respondeu algo inesperado. Tente de novo."
    ApiError.Storage -> "Não foi possível guardar a sessão com segurança neste aparelho."
    is ApiError.OtherUserQueue -> "Há eventos de outra conta ainda não enviados neste aparelho."
    is ApiError.Http -> if (code == "email_unavailable") "Não foi possível enviar o e-mail agora. Tente de novo mais tarde." else when (status) {
        401 -> "E-mail ou senha incorretos"
        403 -> "Acesso negado"
        404 -> message.ifBlank { "Não encontrado" }
        429 -> "Muitas tentativas. Aguarde um pouco e tente de novo."
        in 500..599 -> "O servidor está com problema. Tente de novo em instantes."
        else -> message.replaceFirstChar { it.uppercase() }.ifBlank { "Erro $status" }
    }
}

/** O servidor espera um minuto entre dois códigos para o mesmo e-mail. */
fun ApiError.toCodeRequestMessage(): String =
    if ((this as? ApiError.Http)?.status == 429) "Já enviamos um código há pouco. Aguarde um minuto para pedir outro." else toMessage()
