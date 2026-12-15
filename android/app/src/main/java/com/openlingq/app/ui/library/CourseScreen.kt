package com.openlingq.app.ui.library

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.AppContainer
import com.openlingq.app.R
import com.openlingq.app.data.CourseDetail
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.LessonRow
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class CourseState(val detail: CourseDetail? = null, val refreshing: Boolean = false, val error: String? = null)

class CourseViewModel(private val container: AppContainer, private val id: Long) : ViewModel() {
    private val _state = MutableStateFlow(CourseState())
    val state = _state.asStateFlow()

    init {
        refresh()
    }

    fun refresh() {
        _state.update { it.copy(refreshing = true, error = null) }
        viewModelScope.launch {
            try {
                val detail = container.learning.course(id).value
                _state.update { it.copy(detail = detail, refreshing = false) }
            } catch (e: Exception) {
                _state.update { it.copy(refreshing = false, error = e.userMessage(container.context)) }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CourseScreen(id: Long, title: String, onBack: () -> Unit, onOpenLesson: (Long) -> Unit) {
    val container = appContainer()
    val model = viewModel(key = "course-$id") { CourseViewModel(container, id) }
    val state by model.state.collectAsStateWithLifecycle()
    val detail = state.detail

    Scaffold(
        topBar = {
            TopAppBar(
                title = {
                    Text(detail?.course?.title ?: title, maxLines = 1, overflow = TextOverflow.Ellipsis)
                },
                navigationIcon = {
                    IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                },
            )
        },
    ) { padding ->
        PullToRefreshBox(
            isRefreshing = state.refreshing && detail != null,
            onRefresh = model::refresh,
            modifier = Modifier.padding(padding).fillMaxSize(),
        ) {
            when {
                detail != null -> Readable {
                    LazyColumn(contentPadding = PaddingValues(bottom = 24.dp), modifier = Modifier.fillMaxSize()) {
                        val done = detail.lessons.count { it.completedAt != null }
                        item {
                            Text(
                                listOfNotNull(
                                    detail.course.author,
                                    stringResource(R.string.chapters_read, done, detail.lessons.size),
                                ).joinToString(" · "),
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                            )
                        }
                        itemsIndexed(detail.lessons, key = { _, lesson -> lesson.id }) { index, lesson ->
                            LessonRow(
                                lesson,
                                Modifier.clickable { onOpenLesson(lesson.id) },
                                overline = stringResource(R.string.chapter_number, index + 1),
                            )
                        }
                    }
                }
                state.error != null -> ErrorState(state.error!!, model::refresh)
                else -> Loading()
            }
        }
    }
}
