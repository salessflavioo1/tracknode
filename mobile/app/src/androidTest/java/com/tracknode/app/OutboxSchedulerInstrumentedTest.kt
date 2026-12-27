package com.tracknode.app

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import androidx.work.Configuration
import androidx.work.NetworkType
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.SynchronousExecutor
import androidx.work.testing.WorkManagerTestInitHelper
import com.tracknode.app.data.work.WorkManagerOutboxScheduler
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class OutboxSchedulerInstrumentedTest {
    private lateinit var context: Context
    private lateinit var work: WorkManager

    @Before
    fun setUp() {
        context = ApplicationProvider.getApplicationContext()
        WorkManagerTestInitHelper.initializeTestWorkManager(context, Configuration.Builder().setExecutor(SynchronousExecutor()).build())
        work = WorkManager.getInstance(context)
    }

    private fun infos(): List<WorkInfo> = work.getWorkInfosForUniqueWork(UNIQUE_NAME).get()

    @Test
    fun agendaUmEnvioQueSoRodaComRede() {
        WorkManagerOutboxScheduler(context).schedule()

        val info = infos().single()
        assertEquals("sem rede o trabalho espera", WorkInfo.State.ENQUEUED, info.state)
        assertEquals(NetworkType.CONNECTED, info.constraints.requiredNetworkType)
    }

    @Test
    fun eventoNovoEnquantoUmaRodadaEstaNaFilaNaoFicaPerdido() {
        val scheduler = WorkManagerOutboxScheduler(context)

        scheduler.schedule()
        scheduler.schedule()

        // APPEND_OR_REPLACE encadeia o segundo depois do primeiro (KEEP o descartaria)
        val states = infos().map { it.state }
        assertEquals(2, states.size)
        assertTrue(states.toString(), states.containsAll(listOf(WorkInfo.State.ENQUEUED, WorkInfo.State.BLOCKED)))
    }

    @Test
    fun enviarAgoraNaoFicaAtrasDeUmaRodadaEmEspera() {
        val scheduler = WorkManagerOutboxScheduler(context)
        scheduler.schedule()
        scheduler.retryNow()
        assertEquals(listOf(WorkInfo.State.ENQUEUED), infos().map { it.state }.filter { !it.isFinished })
    }

    private companion object {
        // Contrato com o WorkManager: mudar este nome orfana o trabalho já agendado em aparelhos instalados.
        const val UNIQUE_NAME = "tracknode-outbox"
    }
}
