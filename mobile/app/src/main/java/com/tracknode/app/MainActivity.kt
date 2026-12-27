package com.tracknode.app

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import com.tracknode.app.domain.ScannedCode
import com.tracknode.app.domain.parseScannedCode
import com.tracknode.app.ui.nav.AppRoot
import com.tracknode.app.ui.theme.TrackNodeTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        if (savedInstanceState == null) handleLink(intent) // girar a tela não abre o mesmo link de novo
        setContent {
            TrackNodeTheme {
                Surface(color = MaterialTheme.colorScheme.background) { AppRoot() }
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        handleLink(intent)
    }

    /** O QR impresso abre https://host/v/{id}: só um UUID nesse formato vira navegação (qualquer outro texto é ignorado). */
    private fun handleLink(intent: Intent?) {
        val url = intent?.takeIf { it.action == Intent.ACTION_VIEW }?.dataString ?: return
        (parseScannedCode(url) as? ScannedCode.ProductId)?.let { (application as TrackNodeApp).container.pendingDeepLink.value = it.id }
    }
}
