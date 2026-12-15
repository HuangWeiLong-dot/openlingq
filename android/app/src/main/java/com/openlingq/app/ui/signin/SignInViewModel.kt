package com.openlingq.app.ui.signin

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.R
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
)

class SignInViewModel(application: Application) : AndroidViewModel(application) {
    private val app = application as OpenLingQApp
    private val account = app.container.account
    private val _state = MutableStateFlow(SignInState())
    val state = _state.asStateFlow()

    fun prefill(lastServer: String?) {
        if (lastServer != null && _state.value.address.isEmpty()) _state.update { it.copy(address = lastServer) }
    }

    fun setAddress(value: String) = _state.update { it.copy(address = value, error = null) }
    fun setEmail(value: String) = _state.update { it.copy(email = value, error = null) }
    fun setPassword(value: String) = _state.update { it.copy(password = value, error = null) }
    fun changeServer() = _state.update { it.copy(server = null, instance = null, error = null, password = "") }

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
        if (current.busy || current.email.isBlank() || current.password.isEmpty()) return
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
}
