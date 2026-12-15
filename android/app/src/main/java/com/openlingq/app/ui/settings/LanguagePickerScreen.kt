package com.openlingq.app.ui.settings

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.R
import com.openlingq.app.data.SessionState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.userMessage
import java.util.Locale
import kotlinx.coroutines.launch
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.trackColor

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LanguagePickerScreen(onChosen: () -> Unit, onBack: (() -> Unit)?) {
    val container = appContainer()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val snackbar = remember { SnackbarHostState() }
    val state by container.session.state.collectAsStateWithLifecycle()
    val session = (state as? SessionState.SignedIn)?.session
    val languages = session?.instance?.languages.orEmpty()
    var query by rememberSaveable { mutableStateOf("") }
    var saving by remember { mutableStateOf<String?>(null) }

    LaunchedEffect(languages.isEmpty()) { if (languages.isEmpty()) container.account.refresh() }

    val locale = appLocale()
    val shown = languages
        .map { it to languageName(it.code, it.name, locale) }
        .filter { (language, name) -> query.isBlank() || name.contains(query, true) || language.name.contains(query, true) }
        .sortedBy { it.second }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.choose_language)) },
                navigationIcon = {
                    if (onBack != null) {
                        IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                    }
                },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Readable(Modifier.padding(padding).fillMaxSize()) {
            Column {
                if (saving != null) LinearProgressIndicator(Modifier.fillMaxWidth(), trackColor = trackColor())
                Text(
                    stringResource(R.string.choose_language_hint),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                )
                OutlinedTextField(
                    colors = fieldColors(),
                    value = query,
                    onValueChange = { query = it },
                    placeholder = { Text(stringResource(R.string.search_languages)) },
                    leadingIcon = { Icon(Icons.Outlined.Search, null) },
                    singleLine = true,
                    shape = MaterialTheme.shapes.extraLarge,
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                )
                if (languages.isEmpty()) {
                    Loading()
                } else {
                    LazyColumn(contentPadding = PaddingValues(vertical = 8.dp)) {
                        items(shown, key = { it.first.code }) { (language, name) ->
                            ListItem(
                                modifier = Modifier.clickable(enabled = saving == null) {
                                    saving = language.code
                                    scope.launch {
                                        try {
                                            container.account.setStudyLanguage(language.code)
                                            onChosen()
                                        } catch (e: Exception) {
                                            snackbar.showSnackbar(e.userMessage(context))
                                        }
                                        saving = null
                                    }
                                },
                                headlineContent = { Text(name) },
                                trailingContent = if (language.code == session?.user?.studyLanguage) {
                                    { Icon(Icons.Outlined.Check, null) }
                                } else null,
                            )
                        }
                    }
                }
            }
        }
    }
}

/** Names in the reader's own language read better than the server's English names. */
fun languageName(code: String, fallback: String, locale: Locale): String =
    Locale.forLanguageTag(code).getDisplayLanguage(locale).replaceFirstChar { it.titlecase(locale) }
        .ifBlank { fallback }

/** The app's interface language, which follows the per-app language setting. */
@Composable
@ReadOnlyComposable
fun appLocale(): Locale = LocalConfiguration.current.locales[0]
