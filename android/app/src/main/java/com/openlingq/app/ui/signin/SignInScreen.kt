package com.openlingq.app.ui.signin

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Visibility
import androidx.compose.material.icons.outlined.VisibilityOff
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.openInBrowser
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors

@Composable
fun SignInScreen(lastServer: String?, model: SignInViewModel = viewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val container = appContainer()
    val authCallback by container.authCallback.collectAsStateWithLifecycle()
    LaunchedEffect(lastServer) { model.prefill(lastServer) }
    LaunchedEffect(authCallback) {
        authCallback?.let {
            container.authCallback.value = null
            model.finishGoogle(it)
        }
    }

    Surface(Modifier.fillMaxSize()) {
        Box(
            Modifier.fillMaxSize().safeDrawingPadding().imePadding().verticalScroll(rememberScrollState()),
            contentAlignment = Alignment.Center,
        ) {
            Column(
                Modifier.widthIn(max = 420.dp).fillMaxWidth().padding(24.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                Image(
                    painterResource(R.drawable.ic_logo),
                    contentDescription = null,
                    modifier = Modifier.size(56.dp).clip(RoundedCornerShape(14.dp)),
                )
                AnimatedContent(targetState = state.server == null, label = "step") { askingServer ->
                    if (askingServer) {
                        ServerForm(
                            address = state.address,
                            busy = state.busy,
                            error = state.error,
                            onAddressChange = model::setAddress,
                            onContinue = model::findServer,
                        )
                    } else {
                        CredentialsForm(
                            server = state.server.orEmpty(),
                            email = state.email,
                            password = state.password,
                            busy = state.busy,
                            error = state.error,
                            registration = state.instance?.registration == true,
                            google = state.instance?.providers?.google == true,
                            googleBusy = state.googleBusy,
                            googleError = state.googleError,
                            onGoogle = { model.startGoogle()?.let { openInBrowser(context, it) } },
                            onEmailChange = model::setEmail,
                            onPasswordChange = model::setPassword,
                            onSignIn = model::signIn,
                            onChangeServer = model::changeServer,
                            onRegister = { openInBrowser(context, "${state.server}/register") },
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun ServerForm(
    address: String,
    busy: Boolean,
    error: String?,
    onAddressChange: (String) -> Unit,
    onContinue: () -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Text(stringResource(R.string.server_title), style = MaterialTheme.typography.headlineSmall)
        Text(
            stringResource(R.string.server_hint),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        OutlinedTextField(
            colors = fieldColors(),
            value = address,
            onValueChange = onAddressChange,
            label = { Text(stringResource(R.string.server_label)) },
            placeholder = { Text(stringResource(R.string.server_placeholder)) },
            singleLine = true,
            isError = error != null,
            supportingText = error?.let { { Text(it) } },
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Go, autoCorrectEnabled = false),
            keyboardActions = KeyboardActions(onGo = { onContinue() }),
            modifier = Modifier.fillMaxWidth().testTag("server"),
        )
        BusyButton(stringResource(R.string.server_continue), busy, enabled = address.isNotBlank(), onClick = onContinue)
    }
}

@Composable
private fun CredentialsForm(
    server: String,
    email: String,
    password: String,
    busy: Boolean,
    error: String?,
    registration: Boolean,
    google: Boolean,
    googleBusy: Boolean,
    googleError: String?,
    onGoogle: () -> Unit,
    onEmailChange: (String) -> Unit,
    onPasswordChange: (String) -> Unit,
    onSignIn: () -> Unit,
    onChangeServer: () -> Unit,
    onRegister: () -> Unit,
) {
    var showPassword by rememberSaveable { mutableStateOf(false) }
    val passwordFocus = remember { FocusRequester() }
    Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(R.string.sign_in_title), style = MaterialTheme.typography.headlineSmall)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    stringResource(R.string.sign_in_on, server.substringAfter("://")),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.weight(1f, fill = false),
                )
                TextButton(colors = neutralTextButtonColors(), onClick = onChangeServer) { Text(stringResource(R.string.change_server)) }
            }
        }
        if (google) {
            GoogleButton(busy = googleBusy, enabled = !busy, error = googleError, onClick = onGoogle)
            OrDivider()
        }
        OutlinedTextField(
            colors = fieldColors(),
            value = email,
            onValueChange = onEmailChange,
            label = { Text(stringResource(R.string.email)) },
            placeholder = { Text(stringResource(R.string.email_placeholder)) },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next, autoCorrectEnabled = false),
            keyboardActions = KeyboardActions(onNext = { passwordFocus.requestFocus() }),
            modifier = Modifier.fillMaxWidth().testTag("email"),
        )
        OutlinedTextField(
            colors = fieldColors(),
            value = password,
            onValueChange = onPasswordChange,
            label = { Text(stringResource(R.string.password)) },
            singleLine = true,
            isError = error != null,
            supportingText = error?.let { { Text(it) } },
            visualTransformation = if (showPassword) VisualTransformation.None else PasswordVisualTransformation(),
            trailingIcon = {
                IconButton(onClick = { showPassword = !showPassword }) {
                    Icon(
                        if (showPassword) Icons.Outlined.VisibilityOff else Icons.Outlined.Visibility,
                        stringResource(if (showPassword) R.string.hide_password else R.string.show_password),
                    )
                }
            },
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { onSignIn() }),
            modifier = Modifier.fillMaxWidth().focusRequester(passwordFocus).testTag("password"),
        )
        BusyButton(
            stringResource(R.string.sign_in),
            busy,
            enabled = email.isNotBlank() && password.isNotEmpty() && !googleBusy,
            onClick = onSignIn,
        )
        if (registration) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    stringResource(R.string.new_here),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                TextButton(colors = neutralTextButtonColors(), onClick = onRegister) { Text(stringResource(R.string.create_account)) }
            }
        }
    }
}

@Composable
private fun BusyButton(label: String, busy: Boolean, enabled: Boolean, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        enabled = enabled && !busy,
        modifier = Modifier.fillMaxWidth().height(48.dp),
    ) {
        if (busy) {
            CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onPrimary)
            Spacer(Modifier.size(8.dp))
        }
        Text(label)
    }
}

/** An outline button like the web's, neutral rather than sky, with Google's own colours in the G. */
@Composable
private fun GoogleButton(busy: Boolean, enabled: Boolean, error: String?, onClick: () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        OutlinedButton(
            onClick = onClick,
            enabled = enabled && !busy,
            colors = neutralOutlinedButtonColors(),
            modifier = Modifier.fillMaxWidth().height(48.dp).testTag("google"),
        ) {
            if (busy) {
                CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onSurface)
            } else {
                Image(painterResource(R.drawable.ic_google), contentDescription = null, modifier = Modifier.size(18.dp))
            }
            Spacer(Modifier.size(8.dp))
            Text(stringResource(R.string.continue_with_google))
        }
        if (error != null) {
            Text(
                error,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier.testTag("google_error"),
            )
        }
    }
}

@Composable
private fun OrDivider() {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        HorizontalDivider(Modifier.weight(1f))
        Text(
            stringResource(R.string.or),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        HorizontalDivider(Modifier.weight(1f))
    }
}
