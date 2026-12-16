package com.openlingq.app.data

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn

private val Context.dataStore: DataStore<Preferences> by preferencesDataStore(name = "session")

/** Who is signed in, and where. */
data class Session(val server: String, val token: String, val user: User, val instance: Instance?)

sealed interface SessionState {
    data object Loading : SessionState
    data class SignedOut(val lastServer: String?) : SessionState
    data class SignedIn(val session: Session) : SessionState
}

/** Encrypts the API token with an AES key that never leaves the Android Keystore. */
class TokenCipher(private val alias: String = "openlingq.token") {
    private val keyStore by lazy { KeyStore.getInstance("AndroidKeyStore").apply { load(null) } }

    private fun key(): SecretKey = (keyStore.getEntry(alias, null) as? KeyStore.SecretKeyEntry)?.secretKey
        ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").run {
            init(
                KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                    .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                    .setKeySize(256)
                    .build(),
            )
            generateKey()
        }

    fun encrypt(plain: String): String {
        val cipher = Cipher.getInstance(TRANSFORMATION).apply { init(Cipher.ENCRYPT_MODE, key()) }
        val sealed = cipher.iv + cipher.doFinal(plain.toByteArray())
        return Base64.encodeToString(sealed, Base64.NO_WRAP)
    }

    fun decrypt(encoded: String): String? = runCatching {
        val sealed = Base64.decode(encoded, Base64.NO_WRAP)
        val cipher = Cipher.getInstance(TRANSFORMATION).apply {
            init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, sealed, 0, IV_SIZE))
        }
        String(cipher.doFinal(sealed, IV_SIZE, sealed.size - IV_SIZE))
    }.getOrNull()

    private companion object {
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val IV_SIZE = 12
    }
}

class SessionStore(context: Context, scope: CoroutineScope, private val cipher: TokenCipher = TokenCipher()) {
    private val store = context.dataStore

    val state: StateFlow<SessionState> = store.data
        .map { prefs -> read(prefs) }
        .stateIn(scope, SharingStarted.Eagerly, SessionState.Loading)

    val dynamicColor: StateFlow<Boolean> = store.data
        .map { it[DYNAMIC_COLOR] ?: false }
        .stateIn(scope, SharingStarted.Eagerly, false)

    /** Whether recordings are transcribed on this device with Voz before they're uploaded. */
    val transcribeOnDevice: StateFlow<Boolean> = store.data
        .map { it[TRANSCRIBE_ON_DEVICE] ?: true }
        .stateIn(scope, SharingStarted.Eagerly, true)

    /** Whether a pasted text's language is detected on this device with Tongue. */
    val detectLanguage: StateFlow<Boolean> = store.data
        .map { it[DETECT_LANGUAGE] ?: true }
        .stateIn(scope, SharingStarted.Eagerly, true)

    /** The signed-in session right now, for interceptors that can't suspend. */
    val current: Session? get() = (state.value as? SessionState.SignedIn)?.session

    suspend fun await(): SessionState = state.first { it != SessionState.Loading }

    suspend fun signIn(server: String, token: String, user: User, instance: Instance?) {
        store.edit {
            it[SERVER] = server
            it[TOKEN] = cipher.encrypt(token)
            it[USER] = ApiJson.encodeToString(User.serializer(), user)
            if (instance != null) it[INSTANCE] = ApiJson.encodeToString(Instance.serializer(), instance)
        }
    }

    suspend fun update(user: User) {
        store.edit { it[USER] = ApiJson.encodeToString(User.serializer(), user) }
    }

    suspend fun update(instance: Instance) {
        store.edit { it[INSTANCE] = ApiJson.encodeToString(Instance.serializer(), instance) }
    }

    suspend fun setDynamicColor(enabled: Boolean) {
        store.edit { it[DYNAMIC_COLOR] = enabled }
    }

    suspend fun setTranscribeOnDevice(enabled: Boolean) {
        store.edit { it[TRANSCRIBE_ON_DEVICE] = enabled }
    }

    suspend fun setDetectLanguage(enabled: Boolean) {
        store.edit { it[DETECT_LANGUAGE] = enabled }
    }

    /** Forgets the token and the account but remembers the server for next time. */
    suspend fun signOut() {
        store.edit {
            it.remove(TOKEN)
            it.remove(USER)
        }
    }

    private fun read(prefs: Preferences): SessionState {
        val server = prefs[SERVER]
        val token = prefs[TOKEN]?.let(cipher::decrypt)
        val user = prefs[USER]?.let { runCatching { ApiJson.decodeFromString(User.serializer(), it) }.getOrNull() }
        if (server == null || token == null || user == null) return SessionState.SignedOut(server)
        val instance = prefs[INSTANCE]?.let { runCatching { ApiJson.decodeFromString(Instance.serializer(), it) }.getOrNull() }
        return SessionState.SignedIn(Session(server, token, user, instance))
    }

    private companion object {
        val SERVER = stringPreferencesKey("server")
        val TOKEN = stringPreferencesKey("token")
        val USER = stringPreferencesKey("user")
        val INSTANCE = stringPreferencesKey("instance")
        val DYNAMIC_COLOR = booleanPreferencesKey("dynamic_color")
        val TRANSCRIBE_ON_DEVICE = booleanPreferencesKey("transcribe_on_device")
        val DETECT_LANGUAGE = booleanPreferencesKey("detect_language")
    }
}
