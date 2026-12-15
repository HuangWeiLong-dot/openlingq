package com.openlingq.app.ui.vocabulary

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.data.SaveTerm
import com.openlingq.app.data.Term
import com.openlingq.app.data.TermStatus
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class VocabularyState(
    val filter: TermStatus? = null,
    val search: String = "",
    val terms: List<Term> = emptyList(),
    val page: Int = 0,
    val lastPage: Int = 1,
    val total: Int = 0,
    val loading: Boolean = true,
    val loadingMore: Boolean = false,
    val error: String? = null,
) {
    val hasMore get() = page < lastPage
}

@OptIn(FlowPreview::class)
class VocabularyViewModel(application: Application) : AndroidViewModel(application) {
    private val learning = (application as OpenLingQApp).container.learning
    private val _state = MutableStateFlow(VocabularyState())
    val state = _state.asStateFlow()
    private val _messages = MutableSharedFlow<String>(extraBufferCapacity = 1)
    val messages = _messages.asSharedFlow()
    private val searches = MutableStateFlow("")
    private var loading: Job? = null

    init {
        reload()
        viewModelScope.launch {
            searches.drop(1).debounce(300).distinctUntilChanged().collect { reload() }
        }
    }

    fun setFilter(filter: TermStatus?) {
        if (filter == _state.value.filter) return
        _state.update { it.copy(filter = filter) }
        reload()
    }

    fun setSearch(search: String) {
        _state.update { it.copy(search = search) }
        searches.value = search
    }

    fun reload() {
        loading?.cancel()
        _state.update { it.copy(loading = true, error = null) }
        loading = viewModelScope.launch { load(page = 1) }
    }

    fun loadMore() {
        val current = _state.value
        if (current.loading || current.loadingMore || !current.hasMore) return
        _state.update { it.copy(loadingMore = true) }
        loading = viewModelScope.launch { load(page = current.page + 1) }
    }

    private suspend fun load(page: Int) {
        val current = _state.value
        try {
            val result = learning.terms(current.filter, current.search, page).value
            _state.update {
                it.copy(
                    terms = if (page == 1) result.data else (it.terms + result.data).distinctBy { term -> term.id },
                    page = result.currentPage,
                    lastPage = result.lastPage,
                    total = result.total,
                    loading = false,
                    loadingMore = false,
                )
            }
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            _state.update { it.copy(loading = false, loadingMore = false, error = e.userMessage(getApplication())) }
        }
    }

    fun save(term: Term, status: TermStatus, meaning: String) {
        val updated = term.copy(status = status, meaning = meaning.trim().ifEmpty { null })
        replace(updated)
        viewModelScope.launch {
            try {
                learning.saveTerm(
                    SaveTerm(
                        language = term.language,
                        text = term.text,
                        status = status,
                        meaning = meaning.trim().takeIf { it != term.meaning.orEmpty() },
                    ),
                )
            } catch (e: Exception) {
                replace(term)
                _messages.tryEmit(e.userMessage(getApplication()))
            }
        }
    }

    fun forget(term: Term) {
        _state.update { it.copy(terms = it.terms.filterNot { t -> t.id == term.id }, total = it.total - 1) }
        viewModelScope.launch {
            try {
                learning.deleteTerm(term.id)
            } catch (e: Exception) {
                reload()
                _messages.tryEmit(e.userMessage(getApplication()))
            }
        }
    }

    private fun replace(term: Term) = _state.update { state ->
        val filtered = state.filter
        state.copy(
            terms = state.terms.mapNotNull { t ->
                when {
                    t.id != term.id -> t
                    filtered != null && term.status != filtered -> null
                    else -> term
                }
            },
        )
    }
}
