package com.openlingq.app.data

import java.net.URI
import java.net.URLDecoder
import java.net.URLEncoder
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64

/**
 * Sign in with Google, as described for POST /sessions/social in web/api/openapi.yaml: the app
 * opens the server's Google redirect in a Custom Tab with a PKCE challenge, the server sends the
 * browser back to `openlingq://auth`, and the app trades the code and the verifier for a token.
 */
object GoogleSignIn {
    const val SCHEME = "openlingq"
    const val HOST = "auth"

    private val base64 = Base64.getUrlEncoder().withoutPadding()

    /** 32 random bytes, base64url without padding: 43 characters. */
    fun verifier(random: SecureRandom = SecureRandom()): String =
        base64.encodeToString(ByteArray(32).also(random::nextBytes))

    /** The PKCE S256 challenge: base64url without padding of the verifier's SHA-256. */
    fun challenge(verifier: String): String =
        base64.encodeToString(MessageDigest.getInstance("SHA-256").digest(verifier.toByteArray(Charsets.US_ASCII)))

    fun redirectUrl(server: String, challenge: String, deviceName: String): String =
        "$server/auth/google/redirect?app=1&challenge=${encode(challenge)}&device_name=${encode(deviceName)}"

    /** What the server sent back to `openlingq://auth`, or null for any other address. */
    sealed interface Callback {
        data class Code(val code: String) : Callback
        data class Failed(val message: String) : Callback
        /** The person backed out on Google's side: nothing to show. */
        data object Cancelled : Callback
    }

    fun parse(uri: String?): Callback? {
        val parsed = uri?.let { runCatching { URI(it) }.getOrNull() } ?: return null
        if (!parsed.scheme.equals(SCHEME, ignoreCase = true) || !parsed.host.equals(HOST, ignoreCase = true)) return null
        val query = parsed.rawQuery.orEmpty().split('&').filter { it.isNotEmpty() }.associate { pair ->
            val key = pair.substringBefore('=')
            val value = if ('=' in pair) pair.substringAfter('=') else ""
            decode(key) to decode(value)
        }
        val code = query["code"]
        return when {
            !code.isNullOrEmpty() -> Callback.Code(code)
            query["error"].isNullOrBlank() -> Callback.Cancelled
            else -> Callback.Failed(query.getValue("error"))
        }
    }

    private fun encode(value: String) = URLEncoder.encode(value, "UTF-8").replace("+", "%20")

    private fun decode(value: String) = runCatching { URLDecoder.decode(value, "UTF-8") }.getOrDefault(value)
}
