package com.openlingq.app

import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.openlingq.app.data.ServerAddress
import com.openlingq.app.data.SessionState
import com.openlingq.app.playback.LessonAudio
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * Streams a lesson recording through PlaybackService with the signed-in
 * token. Needs a real server, so it only runs when given one:
 * -Pandroid.testInstrumentationRunnerArguments.server=http://localhost:8000
 * plus email, password and audioLesson (the id of a lesson with a recording).
 */
@RunWith(AndroidJUnit4::class)
class AudioPlaybackTest {
    @Test
    fun streamsALessonRecordingWithTheToken() = runBlocking {
        val args = InstrumentationRegistry.getArguments()
        val server = args.getString("server")
        assumeTrue("no server given", server != null)
        val container = ApplicationProvider.getApplicationContext<OpenLingQApp>().container
        val (address, instance) = container.account.findServer(server!!)
        container.account.signIn(address, instance, args.getString("email")!!, args.getString("password")!!)
        container.session.state.first { it is SessionState.SignedIn }

        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
        val audio = withContext(Dispatchers.Main) {
            LessonAudio(container.context, scope).apply {
                load("${ServerAddress.apiBase(address)}lessons/${args.getString("audioLesson")}/audio", 0, "Test")
            }
        }
        try {
            val loaded = withTimeout(30_000) { audio.state.first { it.ready && it.durationMs > 0 } }
            assertTrue(loaded.durationMs > 1_000)
        } finally {
            withContext(Dispatchers.Main) { audio.release() }
            scope.cancel()
            container.account.signOut()
        }
    }
}
