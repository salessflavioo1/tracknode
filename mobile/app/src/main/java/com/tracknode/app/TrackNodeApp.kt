package com.tracknode.app

import android.app.Application

class TrackNodeApp : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        // Eventos que ficaram na fila de uma sessão anterior saem assim que o app abre com rede.
        container.outboxScheduler.schedule()
    }
}
