package com.openlingq.app.ui.vocabulary

import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Clear
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material.icons.outlined.Translate
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.Term
import com.openlingq.app.data.TermStatus
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.statusName
import com.openlingq.app.ui.library.ConfirmDelete
import com.openlingq.app.ui.theme.LocalWordColors
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun VocabularyScreen(model: VocabularyViewModel = viewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var editing by remember { mutableStateOf<Term?>(null) }
    var forgetting by remember { mutableStateOf<Term?>(null) }
    val list = rememberLazyListState()
    val nearEnd by remember {
        derivedStateOf {
            val last = list.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
            last >= list.layoutInfo.totalItemsCount - 8
        }
    }
    LaunchedEffect(nearEnd, state.terms.size) { if (nearEnd) model.loadMore() }
    LaunchedEffect(Unit) { model.messages.collect { snackbar.showSnackbar(it) } }

    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(R.string.nav_vocabulary)) }) },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Readable(Modifier.padding(padding)) {
            Column(Modifier.fillMaxSize()) {
                OutlinedTextField(
                    colors = fieldColors(),
                    value = state.search,
                    onValueChange = model::setSearch,
                    placeholder = { Text(stringResource(R.string.vocabulary_search)) },
                    leadingIcon = { Icon(Icons.Outlined.Search, null) },
                    trailingIcon = if (state.search.isNotEmpty()) {
                        { IconButton(onClick = { model.setSearch("") }) { Icon(Icons.Outlined.Clear, stringResource(R.string.close)) } }
                    } else null,
                    singleLine = true,
                    shape = MaterialTheme.shapes.extraLarge,
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                )
                Row(
                    Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    (listOf<TermStatus?>(null) + TermStatus.entries).forEach { filter ->
                        FilterChip(
                            selected = state.filter == filter,
                            onClick = { model.setFilter(filter) },
                            label = { Text(if (filter == null) stringResource(R.string.vocabulary_all) else statusName(filter)) },
                        )
                    }
                }
                PullToRefreshBox(
                    isRefreshing = state.loading && state.terms.isNotEmpty(),
                    onRefresh = model::reload,
                    modifier = Modifier.weight(1f),
                ) {
                    when {
                        state.loading && state.terms.isEmpty() -> Loading()
                        state.error != null && state.terms.isEmpty() -> ErrorState(state.error!!, model::reload)
                        state.terms.isEmpty() -> EmptyState(
                            Icons.Outlined.Translate,
                            stringResource(R.string.vocabulary_empty_title),
                            stringResource(R.string.vocabulary_empty_hint),
                        )
                        else -> LazyColumn(state = list, contentPadding = PaddingValues(bottom = 16.dp), modifier = Modifier.fillMaxSize()) {
                            item {
                                Text(
                                    pluralStringResource(R.plurals.vocabulary_count, state.total, state.total),
                                    style = MaterialTheme.typography.labelMedium,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp),
                                )
                            }
                            items(state.terms, key = { it.id }) { term ->
                                TermRow(term, Modifier.clickable { editing = term })
                                HorizontalDivider(Modifier.padding(horizontal = 16.dp), color = MaterialTheme.colorScheme.outlineVariant)
                            }
                            if (state.loadingMore) {
                                item {
                                    Box(Modifier.fillMaxWidth().padding(16.dp), contentAlignment = Alignment.Center) {
                                        CircularProgressIndicator()
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    editing?.let { term ->
        EditTermSheet(
            term = term,
            onDismiss = { editing = null },
            onSave = { status, meaning ->
                model.save(term, status, meaning)
                editing = null
            },
            onForget = {
                editing = null
                forgetting = term
            },
        )
    }
    forgetting?.let { term ->
        ConfirmDelete(
            title = stringResource(R.string.vocabulary_forget),
            text = stringResource(R.string.vocabulary_forget_confirm),
            onConfirm = { model.forget(term) },
            onDismiss = { forgetting = null },
        )
    }
}

private val dueFormat = DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)

private fun formatDue(dueAt: String?): String? = dueAt?.let {
    runCatching { Instant.parse(it).atZone(ZoneId.systemDefault()).format(dueFormat) }.getOrNull()
}

@Composable
fun StatusPill(status: TermStatus) {
    val colors = LocalWordColors.current
    Surface(
        shape = MaterialTheme.shapes.extraSmall,
        color = when (status) {
            TermStatus.Learning -> colors.learning
            else -> MaterialTheme.colorScheme.surfaceContainerHigh
        },
    ) {
        Text(statusName(status), style = MaterialTheme.typography.labelSmall, modifier = Modifier.padding(horizontal = 6.dp, vertical = 2.dp))
    }
}

@Composable
private fun TermRow(term: Term, modifier: Modifier = Modifier) {
    ListItem(
        modifier = modifier,
        headlineContent = { Text(term.text, style = MaterialTheme.typography.titleMedium) },
        supportingContent = {
            Column {
                term.meaning?.let { Text(it, maxLines = 2, overflow = TextOverflow.Ellipsis) }
                if (term.status == TermStatus.Learning) {
                    formatDue(term.dueAt)?.let {
                        Text(
                            stringResource(R.string.vocabulary_due, it),
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        },
        trailingContent = { StatusPill(term.status) },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun EditTermSheet(term: Term, onDismiss: () -> Unit, onSave: (TermStatus, String) -> Unit, onForget: () -> Unit) {
    var status by remember(term.id) { mutableStateOf(term.status) }
    var meaning by remember(term.id) { mutableStateOf(term.meaning.orEmpty()) }
    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(
            Modifier.padding(horizontal = 24.dp).padding(bottom = 16.dp).navigationBarsPadding(),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Text(term.text, style = MaterialTheme.typography.headlineSmall)
            term.context?.let {
                Text(it, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                TermStatus.entries.forEachIndexed { index, option ->
                    SegmentedButton(
                        selected = status == option,
                        onClick = { status = option },
                        shape = SegmentedButtonDefaults.itemShape(index, TermStatus.entries.size),
                    ) { Text(statusName(option), maxLines = 1) }
                }
            }
            OutlinedTextField(
                colors = fieldColors(),
                value = meaning,
                onValueChange = { meaning = it },
                label = { Text(stringResource(R.string.meaning)) },
                placeholder = { Text(stringResource(R.string.meaning_placeholder)) },
                minLines = 2,
                modifier = Modifier.fillMaxWidth(),
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = onForget) {
                    Icon(Icons.Outlined.Delete, null)
                    Text(stringResource(R.string.vocabulary_forget), Modifier.padding(start = 8.dp))
                }
                Box(Modifier.weight(1f))
                Button(onClick = { onSave(status, meaning) }) { Text(stringResource(R.string.save)) }
            }
        }
    }
}
