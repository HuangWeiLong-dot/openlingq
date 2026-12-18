package com.openlingq.app.ui.library

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.AutoStories
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.Edit
import androidx.compose.material.icons.outlined.MenuBook
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.ListItemDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SwipeToDismissBox
import androidx.compose.material3.SwipeToDismissBoxValue
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.IconButton
import androidx.compose.material.icons.outlined.School
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.material3.rememberSwipeToDismissBoxState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.Course
import com.openlingq.app.data.Lesson
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.KindIcon
import com.openlingq.app.ui.components.LessonRow
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralTextButtonColors

private sealed interface Pending {
    data class DeleteLesson(val lesson: Lesson) : Pending
    data class DeleteCourse(val course: Course) : Pending
    data class Rename(val lesson: Lesson) : Pending
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LibraryScreen(
    onOpenLesson: (Long) -> Unit,
    onOpenCourse: (Long, String) -> Unit,
    onImport: () -> Unit,
    onGuidedCourses: () -> Unit = {},
    model: LibraryViewModel = viewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var pending by remember { mutableStateOf<Pending?>(null) }
    LaunchedEffect(Unit) { model.messages.collect { snackbar.showSnackbar(it) } }
    LifecycleResumeEffect(Unit) {
        if (state.library != null) model.refresh(quietly = true)
        onPauseOrDispose { }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.nav_library)) },
                actions = {
                    IconButton(onClick = onGuidedCourses) {
                        Icon(Icons.Outlined.School, stringResource(R.string.guided_title))
                    }
                },
            )
        },
        floatingActionButton = {
            ExtendedFloatingActionButton(
                onClick = onImport,
                icon = { Icon(Icons.Outlined.Add, null) },
                text = { Text(stringResource(R.string.import_lesson)) },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        val library = state.library
        PullToRefreshBox(
            isRefreshing = state.refreshing && library != null,
            onRefresh = { model.refresh() },
            modifier = Modifier.padding(padding).fillMaxSize(),
        ) {
            when {
                library != null && library.lessons.isEmpty() && library.courses.isEmpty() -> EmptyState(
                    Icons.Outlined.AutoStories,
                    stringResource(R.string.library_empty_title),
                    stringResource(R.string.library_empty_hint),
                ) {
                    Button(onClick = onImport) { Text(stringResource(R.string.import_lesson)) }
                }
                library != null -> Readable {
                    LazyColumn(
                        contentPadding = PaddingValues(bottom = 96.dp),
                        modifier = Modifier.fillMaxSize(),
                    ) {
                        if (library.courses.isNotEmpty()) {
                            item { SectionTitle(stringResource(R.string.library_books)) }
                            items(library.courses, key = { "course-${it.id}" }) { course ->
                                Swipeable(onDelete = { pending = Pending.DeleteCourse(course) }) {
                                    CourseRow(
                                        course,
                                        onClick = { onOpenCourse(course.id, course.title) },
                                        onDelete = { pending = Pending.DeleteCourse(course) },
                                    )
                                }
                            }
                        }
                        if (library.lessons.isNotEmpty()) {
                            item { SectionTitle(stringResource(R.string.library_lessons)) }
                            items(library.lessons, key = { "lesson-${it.id}" }) { lesson ->
                                Swipeable(onDelete = { pending = Pending.DeleteLesson(lesson) }) {
                                    LessonItem(
                                        lesson,
                                        onClick = { if (lesson.status != LessonStatus.Processing) onOpenLesson(lesson.id) },
                                        onRename = { pending = Pending.Rename(lesson) },
                                        onDelete = { pending = Pending.DeleteLesson(lesson) },
                                    )
                                }
                            }
                        }
                    }
                }
                state.error != null -> ErrorState(state.error!!, { model.refresh() })
                else -> Loading()
            }
        }
    }

    when (val action = pending) {
        is Pending.DeleteLesson -> ConfirmDelete(
            title = stringResource(R.string.delete_lesson),
            text = stringResource(R.string.delete_lesson_confirm),
            onConfirm = { model.deleteLesson(action.lesson.id) },
            onDismiss = { pending = null },
        )
        is Pending.DeleteCourse -> ConfirmDelete(
            title = stringResource(R.string.delete_book),
            text = stringResource(R.string.delete_book_confirm),
            onConfirm = { model.deleteCourse(action.course.id) },
            onDismiss = { pending = null },
        )
        is Pending.Rename -> RenameDialog(
            initial = action.lesson.title,
            onRename = { model.rename(action.lesson.id, it) },
            onDismiss = { pending = null },
        )
        null -> Unit
    }
}

@Composable
private fun SectionTitle(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.titleSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 4.dp),
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun Swipeable(onDelete: () -> Unit, content: @Composable () -> Unit) {
    val state = rememberSwipeToDismissBoxState()
    LaunchedEffect(state.currentValue) {
        if (state.currentValue == SwipeToDismissBoxValue.EndToStart) {
            onDelete()
            state.snapTo(SwipeToDismissBoxValue.Settled)
        }
    }
    SwipeToDismissBox(
        state = state,
        enableDismissFromStartToEnd = false,
        backgroundContent = {
            val active = state.dismissDirection == SwipeToDismissBoxValue.EndToStart
            Box(
                Modifier.fillMaxSize().background(if (active) MaterialTheme.colorScheme.errorContainer else Color.Transparent)
                    .padding(horizontal = 24.dp),
                contentAlignment = Alignment.CenterEnd,
            ) {
                if (active) Icon(Icons.Outlined.Delete, stringResource(R.string.delete), tint = MaterialTheme.colorScheme.onErrorContainer)
            }
        },
    ) {
        Box(Modifier.background(MaterialTheme.colorScheme.surface)) { content() }
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun LessonItem(lesson: Lesson, onClick: () -> Unit, onRename: () -> Unit, onDelete: () -> Unit) {
    var menu by remember { mutableStateOf(false) }
    Box {
        LessonRow(lesson, Modifier.combinedClickable(onClick = onClick, onLongClick = { menu = true }))
        DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
            DropdownMenuItem(
                text = { Text(stringResource(R.string.rename)) },
                leadingIcon = { Icon(Icons.Outlined.Edit, null) },
                onClick = {
                    menu = false
                    onRename()
                },
            )
            DropdownMenuItem(
                text = { Text(stringResource(R.string.delete)) },
                leadingIcon = { Icon(Icons.Outlined.Delete, null) },
                onClick = {
                    menu = false
                    onDelete()
                },
            )
        }
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun CourseRow(course: Course, onClick: () -> Unit, onDelete: () -> Unit) {
    var menu by remember { mutableStateOf(false) }
    Box {
        ListItem(
            modifier = Modifier.combinedClickable(onClick = onClick, onLongClick = { menu = true }),
            colors = ListItemDefaults.colors(containerColor = Color.Transparent),
            leadingContent = { KindIcon(Icons.Outlined.MenuBook) },
            headlineContent = { Text(course.title, maxLines = 2, overflow = TextOverflow.Ellipsis) },
            supportingContent = {
                Text(
                    listOfNotNull(
                        course.author,
                        pluralStringResource(R.plurals.chapter_count, course.lessonsCount, course.lessonsCount),
                    ).joinToString(" · "),
                )
            },
        )
        DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
            DropdownMenuItem(
                text = { Text(stringResource(R.string.delete_book)) },
                leadingIcon = { Icon(Icons.Outlined.Delete, null) },
                onClick = {
                    menu = false
                    onDelete()
                },
            )
        }
    }
}

@Composable
fun ConfirmDelete(title: String, text: String, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = { Text(text) },
        confirmButton = {
            TextButton(colors = neutralTextButtonColors(), onClick = {
                onConfirm()
                onDismiss()
            }) { Text(stringResource(R.string.delete), color = MaterialTheme.colorScheme.error) }
        },
        dismissButton = { TextButton(colors = neutralTextButtonColors(), onClick = onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}

@Composable
private fun RenameDialog(initial: String, onRename: (String) -> Unit, onDismiss: () -> Unit) {
    var title by remember { mutableStateOf(initial) }
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.rename_lesson)) },
        text = {
            OutlinedTextField(
                colors = fieldColors(),
                value = title,
                onValueChange = { title = it },
                label = { Text(stringResource(R.string.import_title_label)) },
                singleLine = true,
            )
        },
        confirmButton = {
            TextButton(colors = neutralTextButtonColors(), enabled = title.isNotBlank(), onClick = {
                onRename(title)
                onDismiss()
            }) { Text(stringResource(R.string.save)) }
        },
        dismissButton = { TextButton(colors = neutralTextButtonColors(), onClick = onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}
