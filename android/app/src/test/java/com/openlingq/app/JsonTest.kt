package com.openlingq.app

import com.openlingq.app.data.Answer
import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.Cards
import com.openlingq.app.data.Dashboard
import com.openlingq.app.data.Entry
import com.openlingq.app.data.Instance
import com.openlingq.app.data.Lesson
import com.openlingq.app.data.LessonKind
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.data.Library
import com.openlingq.app.data.MineSentence
import com.openlingq.app.data.Reader
import com.openlingq.app.data.SaveTerm
import com.openlingq.app.data.Term
import com.openlingq.app.data.TermPage
import com.openlingq.app.data.TermStatus
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Decodes payloads recorded from a real server. */
class JsonTest {
    private fun fixture(name: String) = javaClass.getResource("/fixtures/$name")!!.readText()

    @Test
    fun instance() {
        val instance = ApiJson.decodeFromString(Instance.serializer(), fixture("instance.json"))
        assertEquals("OpenLingQ", instance.name)
        assertFalse(instance.providers.google)
        val japanese = instance.languages.first { it.code == "ja" }
        assertTrue(japanese.spaceless)
        assertTrue(instance.languages.first { it.code == "ar" }.rtl)
        // Recorded before the server described Desert Ant: the models run, without a key.
        assertTrue(instance.desertant.enabled)
        assertEquals("", instance.desertant.apiKey)
    }

    @Test
    fun instanceWithDesertAnt() {
        val json = """{"name":"OpenLingQ","desertant":{"enabled":false,"api_key":"dal_x"}}"""
        val instance = ApiJson.decodeFromString(Instance.serializer(), json)
        assertFalse(instance.desertant.enabled)
        assertEquals("dal_x", instance.desertant.apiKey)
    }

    @Test
    fun transcript() {
        val words = listOf(com.openlingq.app.data.TimedWord("Hola", 0.08, 0.4))
        val json = ApiJson.encodeToString(kotlinx.serialization.builtins.ListSerializer(com.openlingq.app.data.TimedWord.serializer()), words)
        assertEquals("""[{"text":"Hola","start":0.08,"end":0.4}]""", json)
    }

    @Test
    fun dashboard() {
        val dashboard = ApiJson.decodeFromString(Dashboard.serializer(), fixture("dashboard.json"))
        val stats = dashboard.stats!!
        assertEquals(30, stats.history.size)
        assertTrue(dashboard.recent.isNotEmpty())
    }

    @Test
    fun libraryWithKindsAndStatuses() {
        val library = ApiJson.decodeFromString(Library.serializer(), fixture("library.json"))
        assertTrue(library.lessons.any { it.kind == LessonKind.YouTube && it.youtubeId != null })
        assertEquals(setOf(LessonStatus.Ready, LessonStatus.Failed), library.lessons.map { it.status }.toSet())
        assertTrue(library.lessons.filter { it.status == LessonStatus.Failed }.all { it.error != null })
    }

    @Test
    fun unknownKindsFallBackInsteadOfFailing() {
        val lesson = ApiJson.decodeFromString(
            Lesson.serializer(),
            """{"id":1,"title":"x","language":"es","kind":"podcast","status":"queued"}""",
        )
        assertEquals(LessonKind.Text, lesson.kind)
        assertEquals(LessonStatus.Ready, lesson.status)
    }

    @Test
    fun readers() {
        val text = ApiJson.decodeFromString(Reader.serializer(), fixture("reader-text.json"))
        assertFalse(text.hasAudio)
        assertTrue(text.sentences.all { it.startMs == null })
        assertTrue(text.terms.any { it.status == TermStatus.Learning })

        val video = ApiJson.decodeFromString(Reader.serializer(), fixture("reader-youtube.json"))
        assertNotNull(video.lesson.youtubeId)
        assertTrue(video.sentences.all { it.startMs != null && it.endMs != null })
    }

    @Test
    fun termsReviewsAndLookups() {
        val page = ApiJson.decodeFromString(TermPage.serializer(), fixture("terms.json"))
        assertEquals(page.data.size, page.total)
        assertNotNull(page.data.first().dueAt ?: page.data.last().dueAt)
        val cards = ApiJson.decodeFromString(Cards.serializer(), fixture("reviews.json"))
        assertTrue(cards.cards.all { it.status == TermStatus.Learning })
        assertTrue(cards.cards.all { it.sentences.isEmpty() })
        val entry = ApiJson.decodeFromString(Entry.serializer(), fixture("lookup.json"))
        assertEquals("Noun", entry.definitions.first().partOfSpeech)
    }

    @Test
    fun savingATermLeavesOutWhatShouldBeKept() {
        val keep = ApiJson.encodeToString(SaveTerm.serializer(), SaveTerm("es", "zorro", TermStatus.Known))
        assertEquals("""{"language":"es","text":"zorro","status":"known"}""", keep)
        val clear = ApiJson.encodeToString(SaveTerm.serializer(), SaveTerm("es", "zorro", TermStatus.Learning, meaning = ""))
        assertEquals("""{"language":"es","text":"zorro","status":"learning","meaning":""}""", clear)
    }

    @Test
    fun reviewCardsCarryMinedSentences() {
        val card = ApiJson.decodeFromString(
            Term.serializer(),
            """{"id":3,"language":"es","text":"zorro","status":"learning","srs_reps":2,"sentences":[
                {"id":5,"term_id":3,"text":"Un zorro hambriento.","phrase":"zorro","translation":null,"own":false,
                 "created_at":"2026-12-15T13:54:17Z","updated_at":"2026-12-15T13:54:17Z"}]}""",
        )
        val mined = card.sentences.single()
        assertEquals(3L, mined.termId)
        assertEquals("zorro", mined.phrase)
        assertEquals(null, mined.translation)
    }

    @Test
    fun miningLeavesOutAnEmptyTranslation() {
        val body = ApiJson.encodeToString(MineSentence.serializer(), MineSentence("es", "zorro", "Un zorro.", phrase = "zorro"))
        assertEquals("""{"language":"es","text":"zorro","sentence":"Un zorro.","phrase":"zorro","own":false}""", body)
    }

    @Test
    fun answersAreSnakeCase() {
        assertEquals("""{"term_id":3,"rating":4}""", ApiJson.encodeToString(Answer.serializer(), Answer(3, 4)))
    }
}
