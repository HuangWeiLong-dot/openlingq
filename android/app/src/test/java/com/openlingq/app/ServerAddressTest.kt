package com.openlingq.app

import com.openlingq.app.data.ServerAddress
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ServerAddressTest {
    @Test
    fun localAddressesGetPlainHttp() {
        assertEquals("http://localhost:8000", ServerAddress.normalize("localhost:8000"))
        assertEquals("http://192.168.1.20:8000", ServerAddress.normalize(" 192.168.1.20:8000/ "))
        assertEquals("http://raspberrypi:8000", ServerAddress.normalize("raspberrypi:8000"))
        assertEquals("http://nas.local", ServerAddress.normalize("nas.local"))
    }

    @Test
    fun publicAddressesGetHttps() {
        assertEquals("https://openlingq.example.com", ServerAddress.normalize("openlingq.example.com"))
        assertEquals("https://openlingq.example.com", ServerAddress.normalize("OpenLingQ.Example.com/"))
        assertEquals("https://example.com/lingq", ServerAddress.normalize("example.com/lingq/"))
    }

    @Test
    fun keepsAnExplicitScheme() {
        assertEquals("http://openlingq.example.com", ServerAddress.normalize("http://openlingq.example.com"))
        assertEquals("https://localhost:8443", ServerAddress.normalize("https://localhost:8443"))
    }

    @Test
    fun rejectsWhatCantBeAServer() {
        assertNull(ServerAddress.normalize(""))
        assertNull(ServerAddress.normalize("   "))
        assertNull(ServerAddress.normalize("not a server"))
        assertNull(ServerAddress.normalize("ftp://example.com"))
    }

    @Test
    fun buildsTheApiBase() {
        assertEquals("http://localhost:8000/api/v1/", ServerAddress.apiBase("http://localhost:8000"))
    }
}
