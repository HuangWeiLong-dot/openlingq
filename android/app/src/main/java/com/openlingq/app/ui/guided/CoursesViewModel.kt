package com.openlingq.app.ui.guided

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.data.Catalogue
import com.openlingq.app.data.CoursePath
import com.openlingq.app.data.Lesson
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class CoursesState(
    val catalogue: Catalogue? = null,
    val refreshing: Boolean = false,
    val offline: Boolean = false,
    val error: String? = null,
)

class CoursesViewModel(application: Application) : AndroidViewModel(application) {
    private val guided = (application as OpenLingQApp).container.guided
    private val _state = MutableStateFlow(CoursesState())
    val state = _state.asStateFlow()

    init {
        viewModelScope.launch {
            guided.cachedCatalogue()?.let { cached -> _state.update { if (it.catalogue == null) it.copy(catalogue = cached) else it } }
        }
        refresh()
    }

    /** Reloads; [pulled] shows the spinner, for a pull to refresh rather than a quiet update on return. */
    fun refresh(pulled: Boolean = false) {
        _state.update { it.copy(refreshing = pulled, error = null) }
        viewModelScope.launch {
            try {
                val loaded = guided.catalogue()
                _state.update { it.copy(catalogue = loaded.value, offline = loaded.offline, refreshing = false) }
            } catch (e: Exception) {
                _state.update { it.copy(refreshing = false, error = e.userMessage(getApplication())) }
            }
        }
    }

    fun setGoal(goal: Int) {
        _state.update { state ->
            state.copy(catalogue = state.catalogue?.let { it.copy(stats = it.stats.copy(dailyGoal = goal, goalMet = it.stats.todayXp >= goal)) })
        }
        viewModelScope.launch {
            val stats = runCatching { guided.setGoal(goal) }.getOrNull() ?: return@launch
            _state.update { state -> state.copy(catalogue = state.catalogue?.copy(stats = stats)) }
        }
    }
}

data class PathScreenState(
    val path: CoursePath? = null,
    val refreshing: Boolean = false,
    val offline: Boolean = false,
    val error: String? = null,
    /** The unit whose reading is being opened. */
    val opening: Long? = null,
    val openError: String? = null,
)

class PathViewModel(application: Application, private val slug: String) : AndroidViewModel(application) {
    private val guided = (application as OpenLingQApp).container.guided
    private val _state = MutableStateFlow(PathScreenState())
    val state = _state.asStateFlow()

    init {
        viewModelScope.launch {
            guided.cachedPath(slug)?.let { cached -> _state.update { if (it.path == null) it.copy(path = cached) else it } }
        }
        refresh()
    }

    /** Reloads; [pulled] shows the spinner, for a pull to refresh rather than a quiet update on return. */
    fun refresh(pulled: Boolean = false) {
        _state.update { it.copy(refreshing = pulled, error = null) }
        viewModelScope.launch {
            try {
                val loaded = guided.path(slug)
                _state.update { it.copy(path = loaded.value, offline = loaded.offline, refreshing = false) }
            } catch (e: Exception) {
                _state.update { it.copy(refreshing = false, error = e.userMessage(getApplication())) }
            }
        }
    }

    /** Turns the unit's reading into a library lesson and hands it to [open]. */
    fun openReading(unitId: Long, open: (Lesson) -> Unit) {
        if (_state.value.opening != null) return
        _state.update { it.copy(opening = unitId, openError = null) }
        viewModelScope.launch {
            try {
                val lesson = guided.openReading(unitId)
                _state.update { it.copy(opening = null) }
                open(lesson)
            } catch (e: Exception) {
                _state.update { it.copy(opening = null, openError = e.userMessage(getApplication())) }
            }
        }
    }
}
