package com.openlingq.app.ui.home

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.data.Dashboard
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class HomeState(
    val dashboard: Dashboard? = null,
    val refreshing: Boolean = false,
    val error: String? = null,
)

class HomeViewModel(application: Application) : AndroidViewModel(application) {
    private val container = (application as OpenLingQApp).container
    private val _state = MutableStateFlow(HomeState())
    val state = _state.asStateFlow()

    init {
        refresh()
    }

    fun refresh() {
        _state.update { it.copy(refreshing = true, error = null) }
        viewModelScope.launch {
            try {
                val loaded = container.learning.dashboard()
                _state.update { it.copy(dashboard = loaded.value, refreshing = false) }
            } catch (e: Exception) {
                _state.update { it.copy(refreshing = false, error = e.userMessage(getApplication())) }
            }
        }
    }
}
