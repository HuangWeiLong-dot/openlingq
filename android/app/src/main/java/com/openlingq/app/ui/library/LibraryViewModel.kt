package com.openlingq.app.ui.library

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.data.Library
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class LibraryState(
    val library: Library? = null,
    val refreshing: Boolean = false,
    val error: String? = null,
)

class LibraryViewModel(application: Application) : AndroidViewModel(application) {
    private val learning = (application as OpenLingQApp).container.learning
    private val _state = MutableStateFlow(LibraryState())
    val state = _state.asStateFlow()
    private val _messages = MutableSharedFlow<String>(extraBufferCapacity = 1)
    val messages = _messages.asSharedFlow()
    private var polling: Job? = null

    init {
        viewModelScope.launch {
            learning.cachedLibrary()?.let { cached -> _state.update { if (it.library == null) it.copy(library = cached) else it } }
        }
        refresh()
    }

    fun refresh(quietly: Boolean = false) {
        if (!quietly) _state.update { it.copy(refreshing = true, error = null) }
        viewModelScope.launch {
            try {
                val library = learning.library().value
                _state.update { it.copy(library = library, refreshing = false, error = null) }
                pollWhileProcessing(library)
            } catch (e: Exception) {
                _state.update { it.copy(refreshing = false, error = if (it.library == null) e.userMessage(getApplication()) else null) }
            }
        }
    }

    /** Imports finish in the background: check again until none is still processing. */
    private fun pollWhileProcessing(library: Library) {
        if (library.lessons.none { it.status == LessonStatus.Processing } || polling?.isActive == true) return
        polling = viewModelScope.launch {
            delay(3_000)
            polling = null
            refresh(quietly = true)
        }
    }

    fun deleteLesson(id: Long) = mutate({ learning.deleteLesson(id) }) { library ->
        library.copy(lessons = library.lessons.filterNot { it.id == id })
    }

    fun deleteCourse(id: Long) = mutate({ learning.deleteCourse(id) }) { library ->
        library.copy(courses = library.courses.filterNot { it.id == id })
    }

    fun rename(id: Long, title: String) {
        if (title.isBlank()) return
        mutate({ learning.renameLesson(id, title) }) { library ->
            library.copy(lessons = library.lessons.map { if (it.id == id) it.copy(title = title.trim()) else it })
        }
    }

    private fun mutate(action: suspend () -> Unit, optimistic: (Library) -> Library) {
        val before = _state.value.library ?: return
        _state.update { it.copy(library = optimistic(before)) }
        viewModelScope.launch {
            try {
                action()
                _state.value.library?.let { learning.keep(it) }
            } catch (e: Exception) {
                _state.update { it.copy(library = before) }
                _messages.tryEmit(e.userMessage(getApplication()))
            }
        }
    }
}
