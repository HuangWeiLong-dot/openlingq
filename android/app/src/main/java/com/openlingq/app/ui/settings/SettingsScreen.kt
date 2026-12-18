package com.openlingq.app.ui.settings

import android.os.Build
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Logout
import androidx.compose.material.icons.automirrored.outlined.MenuBook
import androidx.compose.material.icons.outlined.Code
import androidx.compose.material.icons.outlined.Dns
import androidx.compose.material.icons.outlined.GraphicEq
import androidx.compose.material.icons.outlined.Info
import androidx.compose.material.icons.outlined.Language
import androidx.compose.material.icons.outlined.Palette
import androidx.compose.material.icons.outlined.Person
import androidx.compose.material.icons.outlined.TrackChanges
import androidx.compose.material.icons.outlined.Translate
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.ListItemDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.BuildConfig
import com.openlingq.app.R
import com.openlingq.app.data.SessionState
import com.openlingq.app.ondevice.OnDeviceModels
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.openInBrowser
import com.openlingq.app.ui.theme.neutralTextButtonColors
import kotlinx.coroutines.launch

private const val SOURCE_CODE = "https://github.com/alexisbcz/openlingq"

/** The daily goals the server accepts, in XP (PUT /guided/goal). */
private val GOALS = listOf(10, 20, 30, 50)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(onChangeLanguage: () -> Unit) {
    val container = appContainer()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val state by container.session.state.collectAsStateWithLifecycle()
    val dynamicColor by container.session.dynamicColor.collectAsStateWithLifecycle()
    val transcribeOnDevice by container.session.transcribeOnDevice.collectAsStateWithLifecycle()
    val detectLanguage by container.session.detectLanguage.collectAsStateWithLifecycle()
    val session = (state as? SessionState.SignedIn)?.session ?: return
    val language = session.user.studyLanguage.orEmpty().let { code ->
        languageName(code, session.instance?.languages?.firstOrNull { it.code == code }?.name ?: code, appLocale())
    }
    var confirmSignOut by remember { mutableStateOf(false) }
    var dailyGoal by remember { mutableStateOf<Int?>(null) }
    var choosingGoal by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { dailyGoal = runCatching { container.guided.stats().value.dailyGoal }.getOrNull() }

    Scaffold(topBar = { TopAppBar(title = { Text(stringResource(R.string.nav_settings)) }) }) { padding ->
        Readable(Modifier.padding(padding).fillMaxSize()) {
            Column(Modifier.verticalScroll(rememberScrollState()).padding(bottom = 24.dp)) {
                Header(stringResource(R.string.settings_account))
                Row(Icons.Outlined.Person, session.user.name, session.user.email)
                Row(Icons.Outlined.Translate, stringResource(R.string.settings_study_language), language, onClick = onChangeLanguage)
                Row(Icons.Outlined.Dns, stringResource(R.string.settings_server), session.server.substringAfter("://"))
                Row(
                    Icons.AutoMirrored.Outlined.Logout,
                    stringResource(R.string.sign_out),
                    null,
                    onClick = { confirmSignOut = true },
                )

                HorizontalDivider(Modifier.padding(vertical = 8.dp))
                Header(stringResource(R.string.guided_title))
                Row(
                    Icons.Outlined.TrackChanges,
                    stringResource(R.string.guided_goal_label),
                    dailyGoal?.let { stringResource(R.string.guided_goal_option, it) } ?: stringResource(R.string.guided_goal_hint),
                    onClick = { choosingGoal = true },
                )

                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                    HorizontalDivider(Modifier.padding(vertical = 8.dp))
                    Header(stringResource(R.string.settings_appearance))
                    ListItem(
                        modifier = Modifier.clickable { scope.launch { container.session.setDynamicColor(!dynamicColor) } },
                        leadingContent = { Icon(Icons.Outlined.Palette, null) },
                        headlineContent = { Text(stringResource(R.string.settings_dynamic_color)) },
                        supportingContent = { Text(stringResource(R.string.settings_dynamic_color_hint)) },
                        trailingContent = {
                            Switch(checked = dynamicColor, onCheckedChange = { scope.launch { container.session.setDynamicColor(it) } })
                        },
                    )
                }

                if (session.instance?.desertant?.enabled != false) {
                    HorizontalDivider(Modifier.padding(vertical = 8.dp))
                    Header(stringResource(R.string.settings_on_device))
                    Toggle(
                        Icons.Outlined.GraphicEq,
                        stringResource(R.string.settings_transcribe_on_device),
                        stringResource(R.string.settings_transcribe_on_device_hint, OnDeviceModels.VOZ_DOWNLOAD_MB),
                        transcribeOnDevice,
                    ) { scope.launch { container.session.setTranscribeOnDevice(it) } }
                    Toggle(
                        Icons.Outlined.Language,
                        stringResource(R.string.settings_detect_language),
                        stringResource(R.string.settings_detect_language_hint),
                        detectLanguage,
                    ) { scope.launch { container.session.setDetectLanguage(it) } }
                }

                HorizontalDivider(Modifier.padding(vertical = 8.dp))
                Header(stringResource(R.string.settings_about))
                Row(Icons.AutoMirrored.Outlined.MenuBook, stringResource(R.string.settings_docs), null) {
                    openInBrowser(context, "${session.server}/docs")
                }
                Row(Icons.Outlined.Code, stringResource(R.string.settings_source), SOURCE_CODE.substringAfter("://")) {
                    openInBrowser(context, SOURCE_CODE)
                }
                Row(Icons.Outlined.Info, stringResource(R.string.settings_version), BuildConfig.VERSION_NAME)
            }
        }
    }

    if (choosingGoal) {
        AlertDialog(
            onDismissRequest = { choosingGoal = false },
            title = { Text(stringResource(R.string.guided_goal_label)) },
            text = {
                Column(Modifier.selectableGroup()) {
                    Text(
                        stringResource(R.string.guided_goal_hint),
                        style = MaterialTheme.typography.bodyMedium,
                        modifier = Modifier.padding(bottom = 8.dp),
                    )
                    GOALS.forEach { goal ->
                        ListItem(
                            modifier = Modifier.selectable(selected = goal == dailyGoal, role = Role.RadioButton) {
                                choosingGoal = false
                                dailyGoal = goal
                                container.scope.launch { runCatching { container.guided.setGoal(goal) } }
                            },
                            leadingContent = { RadioButton(selected = goal == dailyGoal, onClick = null) },
                            headlineContent = { Text(stringResource(R.string.guided_goal_option, goal)) },
                            colors = ListItemDefaults.colors(containerColor = Color.Transparent),
                        )
                    }
                }
            },
            confirmButton = {},
            dismissButton = { TextButton(colors = neutralTextButtonColors(), onClick = { choosingGoal = false }) { Text(stringResource(R.string.cancel)) } },
        )
    }

    if (confirmSignOut) {
        AlertDialog(
            onDismissRequest = { confirmSignOut = false },
            title = { Text(stringResource(R.string.sign_out)) },
            text = { Text(stringResource(R.string.sign_out_confirm)) },
            confirmButton = {
                TextButton(colors = neutralTextButtonColors(), onClick = {
                    confirmSignOut = false
                    container.scope.launch { container.account.signOut() }
                }) { Text(stringResource(R.string.sign_out), color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = { TextButton(colors = neutralTextButtonColors(), onClick = { confirmSignOut = false }) { Text(stringResource(R.string.cancel)) } },
        )
    }
}

@Composable
private fun Header(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.titleSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 4.dp),
    )
}

@Composable
private fun Row(icon: ImageVector, title: String, value: String?, onClick: (() -> Unit)? = null) {
    ListItem(
        modifier = if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier,
        leadingContent = { Icon(icon, null) },
        headlineContent = { Text(title) },
        supportingContent = value?.let { { Text(it) } },
    )
}

@Composable
private fun Toggle(icon: ImageVector, title: String, hint: String, checked: Boolean, onChange: (Boolean) -> Unit) {
    ListItem(
        modifier = Modifier.clickable { onChange(!checked) },
        leadingContent = { Icon(icon, null) },
        headlineContent = { Text(title) },
        supportingContent = { Text(hint) },
        trailingContent = { Switch(checked = checked, onCheckedChange = onChange) },
    )
}
