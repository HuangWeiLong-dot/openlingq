package com.openlingq.app

import android.app.Application
import android.content.Context
import com.openlingq.app.data.AccountRepository
import com.openlingq.app.data.Api
import com.openlingq.app.data.AppDatabase
import com.openlingq.app.data.Connectivity
import com.openlingq.app.data.Delivery
import com.openlingq.app.data.GuidedRepository
import com.openlingq.app.data.LearningRepository
import com.openlingq.app.data.Outbox
import com.openlingq.app.data.OutboxWorker
import com.openlingq.app.data.PendingWrite
import com.openlingq.app.data.ServerAddress
import com.openlingq.app.data.SessionState
import com.openlingq.app.data.SessionStore
import com.openlingq.app.ondevice.OnDeviceModels
import com.openlingq.app.speech.PhononVoice
import com.openlingq.app.speech.SystemVoice
import com.openlingq.app.speech.Voices
import java.io.IOException
import java.util.Locale
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

class OpenLingQApp : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        container.start()
    }
}

/** Builds and holds the app's long-lived objects. */
class AppContainer(val context: Context) {
    val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    val session = SessionStore(context, scope)
    val database = AppDatabase.open(context)
    val connectivity = Connectivity(context, scope)

    private val _reachable = MutableStateFlow(true)

    /** False after a request failed to reach the server, until one succeeds. */
    val reachable = _reachable.asStateFlow()

    val http: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .addInterceptor(::intercept)
        .build()

    private var api: Pair<String, Api>? = null

    fun api(server: String): Api = synchronized(this) {
        api?.takeIf { it.first == server }?.second ?: Api.create(server, http).also { api = server to it }
    }

    /** The API of the signed-in server. */
    fun api(): Api = api(session.current?.server ?: throw IOException("Not signed in"))

    val outbox = Outbox(database.outbox(), ::deliver)

    /** The last `openlingq://auth` address the browser opened, until the sign-in screen handles it. */
    val authCallback = MutableStateFlow<String?>(null)
    val account = AccountRepository(this)
    val learning = LearningRepository(this)
    val guided = GuidedRepository(this)
    val onDevice = OnDeviceModels(context)

    /** The voices guided courses listen with. */
    val voices: Voices by lazy {
        lateinit var voices: Voices
        voices = Voices(listOf(phonon, SystemVoice(context) { voices.changed() }))
        voices
    }

    /** Phonon, where the server offers a language's model; the system voice everywhere else. */
    val phonon by lazy { PhononVoice(context, http, scope) { voices.changed() } }

    fun start() {
        scope.launch {
            session.state.filterIsInstance<SessionState.SignedIn>().first()
            if (!outbox.flush()) OutboxWorker.schedule(context)
        }
        scope.launch {
            connectivity.online.filter { it }.collect { OutboxWorker.schedule(context) }
        }
        scope.launch(Dispatchers.IO) {
            session.state.filterIsInstance<SessionState.SignedIn>()
                .map { it.session.instance?.speech?.phonon.orEmpty() }
                .distinctUntilChanged()
                .collect { phonon.offer(it) }
        }
    }

    fun markReachable(reachable: Boolean) {
        val regained = reachable && !_reachable.value
        _reachable.value = reachable
        // The worker may be sitting in backoff; the server answering again is the best moment to replay.
        if (regained) scope.launch { outbox.flush() }
    }

    private fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        val builder = request.newBuilder().header("Accept-Language", interfaceLanguage())
        // The audio endpoint streams a file: let the player negotiate it. Uploading one answers in JSON.
        val path = request.url.encodedPath
        if (!path.endsWith("/audio") || path.endsWith("/imports/audio")) builder.header("Accept", "application/json")
        val signedIn = session.current
        if (signedIn != null && request.url.toString().startsWith(signedIn.server)) {
            builder.header("Authorization", "Bearer ${signedIn.token}")
        }
        val response = try {
            chain.proceed(builder.build())
        } catch (e: IOException) {
            markReachable(false)
            throw e
        }
        markReachable(true)
        if (response.code == 401 && signedIn != null && request.url.encodedPath.endsWith("/sessions").not()) {
            // The token was revoked, from the web's API tokens page for instance.
            scope.launch { account.forget() }
        }
        return response
    }

    private suspend fun deliver(write: PendingWrite): Delivery {
        val server = session.current?.server ?: return Delivery.Retry
        val request = Request.Builder()
            .url(ServerAddress.apiBase(server) + write.path)
            .method(write.method, write.body?.toRequestBody("application/json".toMediaType()))
            .build()
        return try {
            withContext(Dispatchers.IO) { http.newCall(request).execute().use { Delivery.of(it.code) } }
        } catch (_: IOException) {
            Delivery.Retry
        }
    }

    companion object {
        fun interfaceLanguage(): String =
            Locale.getDefault().language.takeIf { it in setOf("en", "fr", "es") } ?: "en"
    }
}
