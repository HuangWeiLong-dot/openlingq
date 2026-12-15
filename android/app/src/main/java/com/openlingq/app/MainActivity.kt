package com.openlingq.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.ui.OpenLingQRoot
import com.openlingq.app.ui.theme.OpenLingQTheme
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        val container = (application as OpenLingQApp).container
        if (BuildConfig.DEBUG) signInFromExtras(container)
        setContent {
            val dynamicColor by container.session.dynamicColor.collectAsStateWithLifecycle()
            OpenLingQTheme(dynamicColor = dynamicColor) {
                OpenLingQRoot()
            }
        }
    }

    /**
     * Debug builds only: `adb shell am start -n com.openlingq.app/.MainActivity
     * --es server http://localhost:8000 --es email … --es password …` signs in
     * without typing, for screenshots and manual testing.
     */
    private fun signInFromExtras(container: AppContainer) {
        val server = intent.getStringExtra("server") ?: return
        val email = intent.getStringExtra("email") ?: return
        val password = intent.getStringExtra("password") ?: return
        container.scope.launch {
            runCatching {
                val (address, instance) = container.account.findServer(server)
                container.account.signIn(address, instance, email, password)
            }
        }
    }
}
