package com.openlingq.app

import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.GoogleSignIn
import com.openlingq.app.data.GoogleSignIn.Callback
import com.openlingq.app.data.Instance
import java.security.SecureRandom
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GoogleSignInTest {
    @Test
    fun challengeMatchesRfc7636() {
        // RFC 7636, appendix B.
        assertEquals(
            "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
            GoogleSignIn.challenge("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"),
        )
    }

    @Test
    fun verifierIs32RandomBytesInBase64Url() {
        val verifier = GoogleSignIn.verifier()
        assertEquals(43, verifier.length)
        assertTrue(verifier.matches(Regex("[A-Za-z0-9_-]{43}")))
        assertNotEquals(verifier, GoogleSignIn.verifier())
    }

    @Test
    fun verifierEncodesTheRandomBytes() {
        // RFC 7636's example verifier is these 32 octets, base64url-encoded.
        val octets = intArrayOf(
            116, 24, 223, 180, 151, 153, 224, 37, 79, 250, 96, 125, 216, 173, 187, 186,
            22, 212, 37, 77, 105, 214, 191, 240, 91, 88, 5, 88, 83, 132, 141, 121,
        )
        val fixed = object : SecureRandom() {
            override fun nextBytes(bytes: ByteArray) = octets.forEachIndexed { i, b -> bytes[i] = b.toByte() }
        }
        assertEquals("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk", GoogleSignIn.verifier(fixed))
    }

    @Test
    fun redirectUrlEncodesTheDeviceName() {
        assertEquals(
            "https://openlingq.example.com/auth/google/redirect?app=1&challenge=E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM&device_name=Google%20Pixel%207%20%26%20co",
            GoogleSignIn.redirectUrl("https://openlingq.example.com", "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", "Google Pixel 7 & co"),
        )
    }

    @Test
    fun parsesACode() {
        assertEquals(Callback.Code("abc123"), GoogleSignIn.parse("openlingq://auth?code=abc123"))
        assertEquals(Callback.Code("a b+c"), GoogleSignIn.parse("openlingq://auth?code=a%20b%2Bc"))
    }

    @Test
    fun parsesAnError() {
        assertEquals(Callback.Failed("Test message"), GoogleSignIn.parse("openlingq://auth?error=Test%20message"))
        assertEquals(
            Callback.Failed("Cette adresse est déjà utilisée."),
            GoogleSignIn.parse("openlingq://auth?error=Cette%20adresse%20est%20d%C3%A9j%C3%A0%20utilis%C3%A9e."),
        )
    }

    @Test
    fun anEmptyErrorIsACancel() {
        assertEquals(Callback.Cancelled, GoogleSignIn.parse("openlingq://auth?error="))
        assertEquals(Callback.Cancelled, GoogleSignIn.parse("openlingq://auth?error"))
        assertEquals(Callback.Cancelled, GoogleSignIn.parse("openlingq://auth"))
    }

    @Test
    fun ignoresOtherAddresses() {
        assertNull(GoogleSignIn.parse(null))
        assertNull(GoogleSignIn.parse("https://auth?code=abc"))
        assertNull(GoogleSignIn.parse("openlingq://lesson?code=abc"))
        assertNull(GoogleSignIn.parse("not a uri"))
    }

    @Test
    fun instanceProviders() {
        val on = ApiJson.decodeFromString(Instance.serializer(), """{"name":"OpenLingQ","providers":{"google":true}}""")
        assertTrue(on.providers.google)
        // Servers from before Sign in with Google leave providers out.
        assertFalse(ApiJson.decodeFromString(Instance.serializer(), """{"name":"OpenLingQ"}""").providers.google)
    }
}
