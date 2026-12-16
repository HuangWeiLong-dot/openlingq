import Foundation
import Testing
@testable import OpenLingQ

struct OnDeviceTests {
    @Test func detectsTheLanguageOfALongEnoughText() {
        #expect(OnDevice.detectLanguage("Il était une fois une petite fille qui vivait dans un village près de la forêt.") == "fr")
        #expect(OnDevice.detectLanguage("Había una vez una niña que vivía en un pueblo cerca del bosque.") == "es")
    }

    @Test func saysNothingAboutAShortText() {
        #expect(OnDevice.detectLanguage("la casa") == nil)
    }

    @Test func knowsWhichLanguagesVozTranscribes() {
        #expect(OnDevice.canTranscribe("es"))
        #expect(!OnDevice.canTranscribe("ja"))
    }

    @Test func encodesTheTranscriptAsTheServerReadsIt() throws {
        let json = try JSONEncoder().encode([TranscriptWord(text: "Hola", start: 0, end: 0.4)])
        let words = try #require(JSONSerialization.jsonObject(with: json) as? [[String: Any]])
        #expect(words.first?["text"] as? String == "Hola")
        #expect(words.first?["end"] as? Double == 0.4)
    }
}
