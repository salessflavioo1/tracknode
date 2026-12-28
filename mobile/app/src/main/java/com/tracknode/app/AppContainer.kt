package com.tracknode.app

import android.content.Context
import androidx.room.Room
import com.tracknode.app.core.ProductLabels
import com.tracknode.app.data.api.AuthApi
import com.tracknode.app.data.api.HttpExecutor
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.db.AppDatabase
import com.tracknode.app.data.db.MIGRATION_1_2
import com.tracknode.app.data.db.OutboxDao
import com.tracknode.app.data.repo.CompanyRepository
import com.tracknode.app.data.repo.EventRepository
import com.tracknode.app.data.repo.OutboxProcessor
import com.tracknode.app.data.repo.OutboxScheduler
import com.tracknode.app.data.repo.ProductRepository
import com.tracknode.app.data.repo.SharedPrefsCompanyCache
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

/** O que as telas (ViewModels) usam do container. Interface para os testes JVM montarem os ViewModels com fakes. */
interface AppDeps {
    val sessions: SessionManager
    val sessionStore: SessionStore
    val api: TrackNodeApi
    val products: ProductRepository
    val events: EventRepository
    val company: CompanyRepository
    val outboxDao: OutboxDao
    val outboxScheduler: OutboxScheduler

    /** Sair: encerra a sessão e apaga do aparelho o cache e a fila de quem saiu. */
    suspend fun logout()
}

/** Composição manual das dependências (um app de uma tela de entrada não pede um framework de DI). */
class AppContainer(context: Context) : AppDeps {
    private val appContext = context.applicationContext
    private val json = Json { ignoreUnknownKeys = true }

    // Sem interceptador de log: corpos e cabeçalhos carregam senha e tokens.
    private val httpClient = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .callTimeout(30, TimeUnit.SECONDS)
        .build()

    private val http = HttpExecutor(httpClient, BuildConfig.API_BASE_URL.toHttpUrl())

    private val database = Room.databaseBuilder(appContext, AppDatabase::class.java, "tracknode.db").addMigrations(MIGRATION_1_2).build()

    // A lambda só roda no login, quando o container já está montado (products existe).
    private val localData: LocalDataGuard = LocalDataGuard(
        SharedPrefsLocalDataOwnerStore(appContext),
        queuedEvents = { database.outbox().all().size },
    ) { wipeLocalData() }

    override val sessionStore: SessionStore = KeystoreSessionStore(appContext)
    override val sessions: SessionManager = SessionManager(
        AuthApi(http, json), sessionStore,
        othersQueued = localData::pendingFromOthers,
        beforeSessionStart = localData::claim,
    )
    override val api: TrackNodeApi = TrackNodeApi(http, sessions, json)

    override val outboxScheduler: OutboxScheduler = WorkManagerOutboxScheduler(appContext)

    override val products: ProductRepository = ProductRepository(api, database.products(), database.events(), database.outbox())
    override val events = EventRepository(api, database.outbox(), outboxScheduler)
    override val company = CompanyRepository(api, SharedPrefsCompanyCache(appContext), json)
    val outboxProcessor = OutboxProcessor(api, database.outbox())
    override val outboxDao: OutboxDao = database.outbox()

    val labels = ProductLabels(appContext)

    /** Item aberto por um QR (App Link), até a tela navegar: a ficha pública sem conta, a da equipe com ela. */
    val pendingDeepLink = MutableStateFlow<String?>(null)

    /** Item em que a pessoa tocou "Este item é meu" antes de ter entrado: abre de novo depois do login. */
    val afterLogin = MutableStateFlow<String?>(null)

    override suspend fun logout() {
        sessions.logout()
        wipeLocalData()
        localData.release()
    }

    private suspend fun wipeLocalData() {
        products.wipeLocalData()
        company.clear()
        labels.clear()
    }
}
