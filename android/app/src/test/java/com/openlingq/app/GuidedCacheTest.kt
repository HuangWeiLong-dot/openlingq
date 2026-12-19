package com.openlingq.app

import com.openlingq.app.data.GuidedRepository
import java.util.Locale
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class GuidedCacheTest {
    @Test
    fun theCourseTextsAreCachedByInterfaceLanguage() {
        assertNotEquals(GuidedRepository.catalogueKey("en"), GuidedRepository.catalogueKey("fr"))
        assertNotEquals(GuidedRepository.pathKey("es-en", "fr"), GuidedRepository.pathKey("es-en", "es"))
        assertNotEquals(GuidedRepository.pathKey("es-en", "fr"), GuidedRepository.pathKey("it-en", "fr"))
    }

    @Test
    fun theInterfaceLanguageIsOneTheServerSpeaks() {
        val before = Locale.getDefault()
        try {
            Locale.setDefault(Locale.FRANCE)
            assertEquals("fr", AppContainer.interfaceLanguage())
            Locale.setDefault(Locale.GERMANY)
            assertEquals("en", AppContainer.interfaceLanguage())
        } finally {
            Locale.setDefault(before)
        }
    }
}
