package com.openlingq.app

import android.annotation.SuppressLint
import android.content.Intent
import android.os.Bundle
import android.view.KeyEvent
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.data.GoogleSignIn
import com.openlingq.app.ui.OpenLingQRoot
import com.openlingq.app.ui.components.HardwareKeys
import com.openlingq.app.ui.theme.OpenLingQTheme
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        val container = (application as OpenLingQApp).container
        if (BuildConfig.DEBUG) signInFromExtras(container)
        // A recreated activity still carries the intent it was first started with; that one was handled.
        if (savedInstanceState == null) receiveAuth(intent)
        setContent {
            val dynamicColor by container.session.dynamicColor.collectAsStateWithLifecycle()
            OpenLingQTheme(dynamicColor = dynamicColor) {
                OpenLingQRoot()
            }
        }
    }

    // Lint's RestrictedApi misreads this public Activity method as androidx.core's.
    @SuppressLint("RestrictedApi")
    override fun dispatchKeyEvent(event: KeyEvent): Boolean = HardwareKeys.dispatch(event) || super.dispatchKeyEvent(event)

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        receiveAuth(intent)
    }

    /** Passes the browser's `openlingq://auth` redirect from Sign in with Google on to the sign-in screen. */
    private fun receiveAuth(intent: Intent) {
        val data = intent.data ?: return
        if (data.scheme == GoogleSignIn.SCHEME && data.host == GoogleSignIn.HOST) {
            (application as OpenLingQApp).container.authCallback.value = data.toString()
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
