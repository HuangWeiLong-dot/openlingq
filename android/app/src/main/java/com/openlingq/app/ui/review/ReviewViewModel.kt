package com.openlingq.app.ui.review

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.data.Term
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class ReviewState(
    val queue: List<Term> = emptyList(),
    val total: Int = 0,
    val done: Int = 0,
    val revealed: Boolean = false,
    val loading: Boolean = true,
    val error: String? = null,
) {
    val card get() = queue.firstOrNull()
}

class ReviewViewModel(application: Application) : AndroidViewModel(application) {
    private val learning = (application as OpenLingQApp).container.learning
    private val _state = MutableStateFlow(ReviewState())
    val state = _state.asStateFlow()

    init {
        load()
    }

    fun load() {
        _state.value = ReviewState(loading = true)
        viewModelScope.launch {
            try {
                val cards = learning.reviews().value.cards
                _state.value = ReviewState(queue = cards, total = cards.size, loading = false)
            } catch (e: Exception) {
                _state.value = ReviewState(loading = false, error = e.userMessage(getApplication()))
            }
        }
    }

    /** Reloads when a finished or empty session might have new cards due. */
    fun refreshIfIdle() {
        val current = _state.value
        when {
            current.loading -> Unit
            current.card == null -> load()
            // Words may have changed elsewhere since; only swap the queue before the session starts.
            current.done == 0 && !current.revealed -> viewModelScope.launch {
                val cards = runCatching { learning.reviews().value.cards }.getOrNull() ?: return@launch
                _state.update { if (it.done == 0 && !it.revealed) ReviewState(queue = cards, total = cards.size, loading = false) else it }
            }
        }
    }

    fun reveal() = _state.update { it.copy(revealed = true) }

    fun rate(rating: Int) {
        val card = _state.value.card ?: return
        viewModelScope.launch { runCatching { learning.answer(card.id, rating) } }
        _state.update { state ->
            val rest = state.queue.drop(1)
            state.copy(
                // Forgotten cards come back at the end of this session.
                queue = if (rating == 1) rest + card else rest,
                done = if (rating == 1) state.done else state.done + 1,
                revealed = false,
            )
        }
    }
}
