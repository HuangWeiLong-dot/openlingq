package com.openlingq.app.data

import android.os.Build
import com.openlingq.app.AppContainer
import java.io.IOException

class NotOpenLingQException : IOException("Not an OpenLingQ server")

class AccountRepository(private val container: AppContainer) {
    private val session get() = container.session

    /** Checks that the address answers like an OpenLingQ server. */
    suspend fun findServer(input: String): Pair<String, Instance> {
        val server = ServerAddress.normalize(input) ?: throw IllegalArgumentException(input)
        val instance = try {
            container.api(server).instance()
        } catch (e: kotlinx.serialization.SerializationException) {
            throw NotOpenLingQException()
        } catch (e: retrofit2.HttpException) {
            throw NotOpenLingQException()
        }
        if (instance.name != "OpenLingQ") throw NotOpenLingQException()
        return server to instance
    }

    suspend fun signIn(server: String, instance: Instance?, email: String, password: String) {
        val signedIn = container.api(server).signIn(Credentials(email.trim(), password, deviceName()))
        start(server, instance, signedIn)
    }

    /** Trades the code from `openlingq://auth` and its PKCE verifier for a token. */
    suspend fun signInWithGoogle(server: String, instance: Instance?, code: String, verifier: String) {
        val signedIn = container.api(server).signInWithCode(SocialCode(code, verifier))
        start(server, instance, signedIn)
    }

    private suspend fun start(server: String, instance: Instance?, signedIn: SignedIn) {
        container.database.cache().clear()
        container.outbox.clear()
        session.signIn(server, signedIn.token, signedIn.user, instance)
    }

    /** Names this device in the server's list of sessions, such as "Google Pixel 7". */
    fun deviceName(): String = listOfNotNull(Build.MANUFACTURER?.replaceFirstChar(Char::uppercase), Build.MODEL)
        .joinToString(" ").ifBlank { "Android" }.take(100)

    /** Refreshes the user and the server's languages; quietly does nothing offline. */
    suspend fun refresh(): Profile? {
        val profile = runCatching { container.api().profile() }.getOrNull() ?: return null
        session.update(profile.user)
        container.learning.setDue(profile.due)
        runCatching { container.api().instance() }.getOrNull()?.let { session.update(it) }
        return profile
    }

    suspend fun setStudyLanguage(code: String) {
        val user = container.api().setStudyLanguage(StudyLanguage(code))
        session.update(user)
    }

    suspend fun signOut() {
        runCatching { container.api().signOut() }
        forget()
    }

    /** Signs out on this device only, for when the token no longer works. */
    suspend fun forget() {
        container.outbox.clear()
        container.database.cache().clear()
        session.signOut()
    }
}
