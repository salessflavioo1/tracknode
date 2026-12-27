package com.tracknode.app.data.api

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import okhttp3.Call
import okhttp3.Callback
import okhttp3.HttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import java.io.IOException
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

/** [nextCursor] é o cabeçalho `X-Next-Cursor` das listas paginadas (nulo na última página). */
class HttpReply(val status: Int, val body: String, val nextCursor: String? = null)

/** Só transporte: monta a URL, envia e devolve status + corpo. Lança [IOException] se a rede falhar. */
class HttpExecutor(private val client: OkHttpClient, private val baseUrl: HttpUrl) {

    @Throws(IOException::class)
    suspend fun send(
        method: String,
        segments: List<String>,
        query: Map<String, String> = emptyMap(),
        json: String? = null,
        bearer: String? = null,
    ): HttpReply = withContext(Dispatchers.IO) {
        // IO de propósito: ao retomar depois do await() a corrotina volta à thread de quem chamou (a principal, nos
        // ViewModels), e ler o corpo é leitura de rede bloqueante (NetworkOnMainThreadException em respostas em pedaços).
        // Cada segmento chega CRU e o OkHttp o codifica: um SKU com espaço ou "/" não vira outro caminho.
        val url = baseUrl.newBuilder().apply {
            segments.forEach { addPathSegment(it) }
            query.forEach { (k, v) -> addQueryParameter(k, v) }
        }.build()
        val body = json?.toRequestBody(JSON_TYPE)
        val request = Request.Builder().url(url).method(method, body ?: if (method == "GET") null else EMPTY)
            .header("Accept", "application/json")
            .apply { bearer?.let { header("Authorization", "Bearer $it") } }
            .build()
        client.newCall(request).await().use { response ->
            HttpReply(response.code, response.body.string(), response.header("X-Next-Cursor")?.takeIf { it.isNotBlank() })
        }
    }

    /** Arquivo de uma rota pública; nulo se a resposta não for 2xx. */
    @Throws(IOException::class)
    suspend fun bytes(segments: List<String>): ByteArray? = withContext(Dispatchers.IO) {
        val url = baseUrl.newBuilder().apply { segments.forEach { addPathSegment(it) } }.build()
        client.newCall(Request.Builder().url(url).build()).await().use { if (it.isSuccessful) it.body.bytes() else null }
    }

    private companion object {
        val JSON_TYPE = "application/json; charset=utf-8".toMediaType()
        val EMPTY = ByteArray(0).toRequestBody()
    }
}

private suspend fun Call.await(): Response = suspendCancellableCoroutine { cont ->
    cont.invokeOnCancellation { cancel() }
    enqueue(object : Callback {
        override fun onFailure(call: Call, e: IOException) {
            if (cont.isActive) cont.resumeWithException(e)
        }

        override fun onResponse(call: Call, response: Response) {
            cont.resume(response) { _, _, _ -> response.close() }
        }
    })
}
