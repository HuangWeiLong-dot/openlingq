import Foundation
import Tongue
import Voz

/// Desert Ant Labs' on-device models (desertant.com): Voz transcribes a
/// recording before it's uploaded, Tongue names the language of a pasted text.
/// Both are on by default; the server can turn them off for everyone, and the
/// user for this device in Settings or the import screen.
enum OnDevice {
    /// `UserDefaults` keys for the user's switches.
    static let transcribeKey = "olq.onDevice.transcribe"
    static let detectLanguageKey = "olq.onDevice.detectLanguage"

    /// The size of Voz's first-use download, as the import screen shows it.
    static let vozDownloadSize = "337 MB"

    /// Passes the server's Desert Ant key to the SDK, once, before a model loads.
    @MainActor static func configure(_ instance: Instance) {
        guard !configured, let key = instance.desertant?.apiKey, !key.isEmpty else { return }
        DesertAnt.configure(apiKey: key)
        configured = true
    }

    @MainActor private static var configured = false

    // MARK: Voz

    static func canTranscribe(_ language: String) -> Bool {
        Voz.supportedLanguages.contains(language)
    }

    static var isVozDownloaded: Bool { Voz.isDownloaded() }

    // MARK: Tongue

    /// Texts shorter than this say too little about their language to suggest another.
    static let minimumDetectionLength = 20

    /// The language `text` is confidently written in, or nil when Tongue isn't sure.
    static func detectLanguage(_ text: String) -> String? {
        let text = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard text.count >= minimumDetectionLength, let tongue = tongue else { return nil }
        let detection = tongue.detect(text)
        guard detection.reliability == .confident, !detection.isTooCloseToCall else { return nil }
        return detection.language
    }

    /// Loaded once: the model is 2 MB and ships in the app.
    private static let tongue: Tongue? = try? Tongue()
}

/// One word Voz heard, as `POST /imports/audio` takes it in `transcript`.
struct TranscriptWord: Codable, Sendable {
    let text: String
    let start: Double
    let end: Double
}

/// Keeps one Voz recognizer for the app's lifetime, as the SDK asks.
actor Transcriber {
    static let shared = Transcriber()

    enum Phase: Sendable {
        case downloading(Double)
        case transcribing(Double)
    }

    private var voz: Voz?

    /// Transcribes the recording at `url`, downloading the model first if needed.
    func transcribe(_ url: URL, progress: @escaping @Sendable (Phase) -> Void) async throws -> [TranscriptWord] {
        let voz = try await recognizer(progress: progress)
        progress(.transcribing(0))
        let result = try await voz.transcribe(url) { progress(.transcribing($0.fractionCompleted)) }
        return result.words.map { TranscriptWord(text: $0.text, start: $0.start, end: $0.end) }
    }

    private func recognizer(progress: @escaping @Sendable (Phase) -> Void) async throws -> Voz {
        if let voz { return voz }
        let loaded = try await Voz { progress(.downloading($0.fraction)) }
        voz = loaded
        return loaded
    }
}
