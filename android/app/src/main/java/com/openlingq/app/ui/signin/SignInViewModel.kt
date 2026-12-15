package com.openlingq.app.ui.signin

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.R
import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.GoogleSignIn
import com.openlingq.app.data.Instance
import com.openlingq.app.data.NotOpenLingQException
import com.openlingq.app.ui.components.userMessage
import java.io.IOException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class SignInState(
    val address: String = "",
    /** Set once the address answered like an OpenLingQ server. */
    val server: String? = null,
    val instance: Instance? = null,
    val email: String = "",
    val password: String = "",
    val busy: Boolean = false,
    val error: String? = null,
    /** Trading the code from Google for a token. */
    val googleBusy: Boolean = false,
    val googleError: String? = null,
)

class SignInViewModel(application: Application, private val saved: SavedStateHandle) : AndroidViewModel(application) {
    private val app = application as OpenLingQApp
    private val account = app.container.account
    private val _state = MutableStateFlow(SignInState())
    val state = _state.asStateFlow()

    fun prefill(lastServer: String?) {
        if (lastServer != null && _state.value.address.isEmpty()) _state.update { it.copy(address = lastServer) }
    }

    fun setAddress(value: String) = _state.update { it.copy(address = value, error = null) }
    fun setEmail(value: String) = _state.update { it.copy(email = value, error = null, googleError = null) }
    fun setPassword(value: String) = _state.update { it.copy(password = value, error = null, googleError = null) }
    fun changeServer() = _state.update { it.copy(server = null, instance = null, error = null, googleError = null, password = "") }

    fun findServer() {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            try {
                val (server, instance) = account.findServer(_state.value.address)
                _state.update { it.copy(busy = false, server = server, instance = instance, address = server) }
            } catch (e: Exception) {
                val message = when (e) {
                    is IllegalArgumentException -> R.string.server_invalid
                    is NotOpenLingQException -> R.string.server_not_found
                    is IOException -> R.string.server_unreachable
                    else -> R.string.server_not_found
                }
                _state.update { it.copy(busy = false, error = app.getString(message)) }
            }
        }
    }

    fun signIn() {
        val current = _state.value
        val server = current.server ?: return
        if (current.busy || current.googleBusy || current.email.isBlank() || current.password.isEmpty()) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            try {
                account.signIn(server, current.instance, current.email, current.password)
                _state.update { it.copy(busy = false, password = "") }
            } catch (e: Exception) {
                _state.update { it.copy(busy = false, error = e.userMessage(app)) }
            }
        }
    }

    /**
     * Starts Sign in with Google and returns the address to open in a Custom Tab. The verifier
     * and the server wait in the saved state, so they survive the process being killed while
     * the browser is in front.
     */
    fun startGoogle(): String? {
        val current = _state.value
        val server = current.server ?: return null
        if (current.busy || current.googleBusy) return null
        val verifier = GoogleSignIn.verifier()
        saved[VERIFIER] = verifier
        saved[SERVER] = server
        saved[INSTANCE] = current.instance?.let { ApiJson.encodeToString(Instance.serializer(), it) }
        _state.update { it.copy(error = null, googleError = null) }
        return GoogleSignIn.redirectUrl(server, GoogleSignIn.challenge(verifier), account.deviceName())
    }

    /** Handles the browser coming back to `openlingq://auth`. */
    fun finishGoogle(uri: String) {
        val callback = GoogleSignIn.parse(uri) ?: return
        val verifier = saved.get<String>(VERIFIER)
        val server = saved.get<String>(SERVER)
        val instance = saved.get<String>(INSTANCE)
            ?.let { runCatching { ApiJson.decodeFromString(Instance.serializer(), it) }.getOrNull() }
        // A code works once, and so does its verifier.
        saved.remove<String>(VERIFIER)
        // After the process was killed the screen starts over at the server step; go back to sign-in.
        if (server != null && _state.value.server == null) {
            _state.update { it.copy(server = server, instance = instance, address = server) }
        }
        when (callback) {
            GoogleSignIn.Callback.Cancelled -> Unit
            is GoogleSignIn.Callback.Failed -> _state.update { it.copy(googleError = callback.message) }
            is GoogleSignIn.Callback.Code -> {
                if (verifier == null || server == null) {
                    _state.update { it.copy(googleError = app.getString(R.string.error_generic)) }
                    return
                }
                _state.update { it.copy(googleBusy = true, error = null, googleError = null) }
                viewModelScope.launch {
                    try {
                        account.signInWithGoogle(server, instance ?: _state.value.instance, callback.code, verifier)
                        _state.update { it.copy(googleBusy = false) }
                    } catch (e: Exception) {
                        _state.update { it.copy(googleBusy = false, googleError = e.userMessage(app)) }
                    }
                }
            }
        }
    }

    private companion object {
        const val VERIFIER = "google.verifier"
        const val SERVER = "google.server"
        const val INSTANCE = "google.instance"
    }
}
