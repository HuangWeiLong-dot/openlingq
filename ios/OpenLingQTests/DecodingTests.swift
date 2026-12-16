import Foundation
import Testing
@testable import OpenLingQ

private final class Fixtures {
    static func data(_ name: String) throws -> Data {
        let url = try #require(Bundle(for: Fixtures.self).url(forResource: name, withExtension: "json"))
        return try Data(contentsOf: url)
    }

    static func decode<T: Decodable>(_ name: String, as type: T.Type = T.self) throws -> T {
        try JSON.decoder.decode(T.self, from: data(name))
    }
}

struct DecodingTests {
    @Test func decodesTheInstance() throws {
        let instance: Instance = try Fixtures.decode("instance")
        #expect(instance.registration)
        #expect(instance.language("ja")?.spaceless == true)
        #expect(instance.language("ar")?.rtl == true)
        #expect(instance.offersGoogle)
    }

    @Test func anInstanceWithoutProvidersOffersNoGoogle() throws {
        let instance = try JSON.decoder.decode(Instance.self, from: Data(#"{"name":"OpenLingQ","registration":true,"languages":[]}"#.utf8))
        #expect(!instance.offersGoogle)
    }

    @Test func anOlderServerLeavesTheOnDeviceModelsOn() throws {
        let instance = try JSON.decoder.decode(Instance.self, from: Data(#"{"name":"OpenLingQ","registration":true,"languages":[]}"#.utf8))
        #expect(instance.runsOnDeviceModels)
        #expect(instance.desertant?.apiKey == nil)
    }

    @Test func decodesTheDesertAntSettings() throws {
        let instance = try JSON.decoder.decode(Instance.self, from: Data(#"{"name":"OpenLingQ","registration":true,"languages":[],"desertant":{"enabled":false,"api_key":"atk_x"}}"#.utf8))
        #expect(!instance.runsOnDeviceModels)
        #expect(instance.desertant?.apiKey == "atk_x")
    }

    @Test func decodesASignIn() throws {
        let signedIn: SignedIn = try Fixtures.decode("session")
        #expect(signedIn.token == "olq_fixture")
        #expect(signedIn.user.studyLanguage == "es")
    }

    @Test func decodesTheDashboard() throws {
        let dashboard: Dashboard = try Fixtures.decode("dashboard")
        let stats = try #require(dashboard.stats)
        #expect(stats.known == 1)
        #expect(stats.history.count == 3)
        #expect(stats.history.last?.date != nil)
        #expect(dashboard.recent.first?.openedAt != nil)
    }

    @Test func decodesTheLibrary() throws {
        let library: Library = try Fixtures.decode("lessons")
        #expect(library.lessons.map(\.kind) == [.youtube, .article])
        #expect(library.lessons[0].youtubeId == "-Q5HjPa8iqk")
        #expect(library.lessons[1].status == .processing)
    }

    @Test func decodesAReader() throws {
        let reader: Reader = try Fixtures.decode("reader-text")
        #expect(reader.sentences.count == 7)
        #expect(reader.sentences[2].paragraph == 1)
        #expect(reader.terms.first?.text == "tarde")
        #expect(reader.terms.first?.status == .known)
        #expect(reader.hasAudio == false)
        #expect(reader.next == nil)
        #expect(reader.language.code == "es")
    }

    @Test func decodesTimedSentences() throws {
        let reader: Reader = try Fixtures.decode("reader-youtube")
        #expect(reader.sentences[0].startMs == 480)
        #expect(reader.sentences[0].endMs == 5100)
    }

    @Test func decodesAPageOfTerms() throws {
        let page: TermsPage = try Fixtures.decode("terms")
        #expect(page.total == 1)
        #expect(page.lastPage == 1)
        #expect(page.data.first?.context?.hasPrefix("Una tarde") == true)
    }

    @Test func decodesALookup() throws {
        let entry: LookupEntry = try Fixtures.decode("lookup")
        #expect(entry.definitions.first?.partOfSpeech == "Noun")
        #expect(entry.lemma == "")
    }

    @Test func roundTripsThroughTheCache() throws {
        let reader: Reader = try Fixtures.decode("reader-youtube")
        let directory = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
        let cache = DiskCache(directory: directory)
        cache.save(reader, "reader-3")
        let cached: Reader = try #require(cache.load("reader-3"))
        #expect(cached.sentences == reader.sentences)
        #expect(cached.lesson.title == reader.lesson.title)
        // The cache keeps milliseconds, which is all the app needs.
        let original = try #require(reader.lesson.openedAt)
        let restored = try #require(cached.lesson.openedAt)
        #expect(abs(restored.timeIntervalSince(original)) < 0.001)
        try? FileManager.default.removeItem(at: directory)
    }

    @Test(arguments: [
        "2026-12-15T11:00:26.641499Z",
        "2026-12-15T11:00:26.123Z",
        "2026-12-15T11:00:26Z",
        "2026-12-15T12:00:26.641499123+01:00",
    ])
    func parsesServerDates(text: String) throws {
        let date = try #require(JSON.parseDate(text))
        #expect(abs(date.timeIntervalSince1970 - 1_797_332_426) < 1)
    }
}
