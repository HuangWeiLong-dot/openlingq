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
        val device = listOfNotNull(Build.MANUFACTURER?.replaceFirstChar(Char::uppercase), Build.MODEL)
            .joinToString(" ").ifBlank { "Android" }
        val signedIn = container.api(server).signIn(Credentials(email.trim(), password, device.take(100)))
        container.database.cache().clear()
        container.outbox.clear()
        session.signIn(server, signedIn.token, signedIn.user, instance)
    }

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
