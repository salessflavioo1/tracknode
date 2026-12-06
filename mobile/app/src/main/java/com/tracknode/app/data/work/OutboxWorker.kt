package com.tracknode.app.data.work

import android.content.Context
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import com.tracknode.app.TrackNodeApp
import com.tracknode.app.data.repo.OutboxOutcome
import com.tracknode.app.data.repo.OutboxScheduler
import java.util.concurrent.TimeUnit

/** Envia a fila de eventos quando há rede. A lógica vive em [com.tracknode.app.data.repo.OutboxProcessor]. */
class OutboxWorker(context: Context, params: WorkerParameters) : CoroutineWorker(context, params) {
    override suspend fun doWork(): Result {
        val container = (applicationContext as TrackNodeApp).container
        return when (container.outboxProcessor.drain()) {
            OutboxOutcome.Drained -> Result.success()
            OutboxOutcome.RetryLater -> Result.retry()
            // Sem sessão não adianta insistir: o login agenda de novo.
            OutboxOutcome.NeedsLogin -> Result.success()
        }
    }
}

class WorkManagerOutboxScheduler(private val context: Context) : OutboxScheduler {
    override fun schedule() {
        val request = OneTimeWorkRequestBuilder<OutboxWorker>()
            .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
            .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 30, TimeUnit.SECONDS)
            .build()
        // APPEND: um evento enfileirado enquanto uma rodada roda não fica esperando a próxima abertura do app.
        WorkManager.getInstance(context).enqueueUniqueWork(UNIQUE_NAME, ExistingWorkPolicy.APPEND_OR_REPLACE, request)
    }

    private companion object {
        const val UNIQUE_NAME = "tracknode-outbox"
    }
}
