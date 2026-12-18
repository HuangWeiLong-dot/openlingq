import Foundation
import PhononTTS
import Testing
@testable import OpenLingQ

/// A server that ran `speech:download en`, so it serves the English Core ML bundle, such as
/// `localhost:4496`. Set `TEST_RUNNER_OLQ_PHONON_SERVER` for `xcodebuild test`.
private let phononServer = ProcessInfo.processInfo.environment["OLQ_PHONON_SERVER"]

/// Downloads a real bundle (about 100 MB) and speaks with it, so it is opt-in.
@Suite(.enabled(if: phononServer != nil, "Set OLQ_PHONON_SERVER to a server with the English Core ML bundle"))
struct PhononBundleTests {
    @Test(.timeLimit(.minutes(10)))
    func downloadsTheEnglishBundleAndSpeaksWithTheServersVoice() async throws {
        let address = try #require(phononServer)
        let server = try #require(URL(string: address.contains("://") ? address : "http://\(address)"))
        let (data, _) = try await URLSession.shared.data(from: server.appending(path: "api/v1/instance"))
        let instance = try JSON.decoder.decode(Instance.self, from: data)
        let model = try #require(instance.phononModels["en"], "The server offers no Core ML bundle for English")
        #expect(model.bundle.absoluteString.hasSuffix("/speech/en/coreml/"))

        let directory = FileManager.default.temporaryDirectory
            .appending(path: "phonon-\(UUID().uuidString)/en", directoryHint: .isDirectory)
        defer { try? FileManager.default.removeItem(at: directory.deletingLastPathComponent()) }
        try FileManager.default.createDirectory(at: directory.deletingLastPathComponent(), withIntermediateDirectories: true)
        try await PhononModels.download(from: model.bundle, to: directory)
        #expect(PhononModels.isInstalled(at: directory))
        // Voice files with spaces in their names came through percent-encoded.
        let voices = try FileManager.default.contentsOfDirectory(atPath: directory.appending(path: "voices").path)
        #expect(voices.contains("\(model.voice).safetensors"))
        #expect(voices.contains { $0.contains(" ") })

        // The same export again: kept, nothing replaced.
        let stamp = try FileManager.default.attributesOfItem(atPath: directory.appending(path: "bundle.json").path)[.modificationDate] as? Date
        try await PhononModels.download(from: model.bundle, to: directory)
        let again = try FileManager.default.attributesOfItem(atPath: directory.appending(path: "bundle.json").path)[.modificationDate] as? Date
        #expect(stamp == again)

        let phonon = try await Speaker.load(directory, language: "en", voice: model.voice)
        // The bundle's voices are sorted: the first one isn't the server's.
        #expect(phonon.voices.first != model.voice)
        #expect(phonon.voice == model.voice)
        let samples = try await phonon.synthesize("Hello, how are you today?")
        #expect(Double(samples.count) > Phonon.sampleRate / 2)

        await #expect(throws: PhononError.self) {
            _ = try await Speaker.load(directory, language: "en", voice: "No Such Voice")
        }
    }
}
