package com.tracknode.app.data.api

/** Falhas previsíveis viajam como valor: a tela decide o texto de cada uma. */
sealed interface ApiError {
    data class Http(val status: Int, val code: String?, val message: String) : ApiError

    /** Sem conexão ou servidor inalcançável. Nunca desloga o usuário. */
    data object Network : ApiError

    /** O refresh token foi recusado: só o login resolve. */
    data object SessionExpired : ApiError

    data object InvalidResponse : ApiError

    /** O aparelho não conseguiu guardar a sessão com segurança (Keystore indisponível): o login não vale. */
    data object Storage : ApiError

    /**
     * Credenciais aceitas, mas a fila do aparelho tem [pending] eventos de outra conta que o login apagaria.
     * O login só segue depois que a pessoa confirmar (SessionManager.login com discardOthersQueue).
     */
    data class OtherUserQueue(val pending: Int) : ApiError
}

sealed interface ApiResult<out T> {
    data class Ok<T>(val value: T) : ApiResult<T>
    data class Failure(val error: ApiError) : ApiResult<Nothing>
}

inline fun <T, R> ApiResult<T>.map(transform: (T) -> R): ApiResult<R> = when (this) {
    is ApiResult.Ok -> ApiResult.Ok(transform(value))
    is ApiResult.Failure -> this
}
