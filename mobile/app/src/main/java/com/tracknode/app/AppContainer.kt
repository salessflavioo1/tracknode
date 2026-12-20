package com.tracknode.app

import android.content.Context
import androidx.room.Room
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.HttpExecutor
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.AppDatabase
import com.tracknode.app.data.repo.EventRepository
import com.tracknode.app.data.repo.OutboxProcessor
import com.tracknode.app.data.repo.OutboxScheduler
import com.tracknode.app.data.repo.ProductRepository
import com.tracknode.app.data.session.KeystoreSessionStore
import com.tracknode.app.data.session.LocalDataGuard
import com.tracknode.app.data.session.SharedPrefsLocalDataOwnerStore
import com.tracknode.app.data.session.SessionManager
import com.tracknode.app.data.session.SessionStore
import com.tracknode.app.data.work.WorkManagerOutboxScheduler
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import java.util.concurrent.TimeUnit

/** Composição manual das dependências (um app de uma tela de entrada não pede um framework de DI). */
class AppContainer(context: Context) {
    private val appContext = context.applicationContext
    private val json = Json { ignoreUnknownKeys = true }

    // Sem interceptador de log: corpos e cabeçalhos carregam senha e tokens.
    private val httpClient = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .callTimeout(30, TimeUnit.SECONDS)
        .build()

    private val http = HttpExecutor(httpClient, BuildConfig.API_BASE_URL.toHttpUrl())

    private val database = Room.databaseBuilder(appContext, AppDatabase::class.java, "tracknode.db").build()

    // A lambda só roda no login, quando o container já está montado (products existe).
    private val localData: LocalDataGuard = LocalDataGuard(
        SharedPrefsLocalDataOwnerStore(appContext),
        queuedEvents = { database.outbox().all().size },
    ) { products.wipeLocalData() }

    val sessionStore: SessionStore = KeystoreSessionStore(appContext)
    val sessions: SessionManager = SessionManager(
        AuthApi(http, json), sessionStore,
        othersQueued = localData::pendingFromOthers,
        beforeSessionStart = localData::claim,
    )
    val api: TrackNodeApi = TrackNodeApi(http, sessions, json)

    val outboxScheduler: OutboxScheduler = WorkManagerOutboxScheduler(appContext)

    val products: ProductRepository = ProductRepository(api, database.products(), database.events(), database.outbox())
    val events = EventRepository(api, database.outbox(), outboxScheduler)
    val outboxProcessor = OutboxProcessor(api, database.outbox())
    val outboxDao = database.outbox()

    /** Produto aberto por um QR (App Link) antes do login: abre depois que entrar. */
    val pendingDeepLink = MutableStateFlow<String?>(null)

    suspend fun logout() {
        sessions.logout()
        products.wipeLocalData()
        localData.release()
    }
}
