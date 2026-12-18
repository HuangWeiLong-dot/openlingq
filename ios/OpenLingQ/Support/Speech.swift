import AVFoundation
import Foundation
import Observation
import PhononTTS

/// Reads text aloud for the guided courses. Gradium's Phonon runs on the
/// device where the server offers a model for the language (downloaded the
/// first time, never shipped in the app); otherwise the system's voices
/// speak. Where neither has a voice, `hasVoice` is false and the player shows
/// the meaning instead.
@MainActor @Observable
final class Speaker {
    static let shared = Speaker()

    /// `UserDefaults` key for the switch in Settings.
    static let naturalVoicesKey = "olq.onDevice.naturalVoices"

    enum ModelState: Equatable {
        case downloading(Double)
        case ready
        case failed
    }

    /// Phonon's models, by language, as far as they got.
    private(set) var models: [String: ModelState] = [:]

    /// Where the server serves each language's Phonon model bundle.
    @ObservationIgnored private var sources: [String: URL] = [:]
    @ObservationIgnored private var loaded: [String: Phonon] = [:]
    @ObservationIgnored private var player: StreamPlayer?
    @ObservationIgnored private var speaking: Task<Void, Never>?
    @ObservationIgnored private let synthesizer = AVSpeechSynthesizer()

    private var naturalVoices: Bool {
        UserDefaults.standard.object(forKey: Self.naturalVoicesKey) as? Bool ?? true
    }

    /// Takes the server's Phonon models, by language code.
    func configure(models: [String: URL]) {
        sources = models
    }

    /// Whether the language has a Phonon model on this server.
    func offersNaturalVoice(_ language: String) -> Bool {
        naturalVoices && sources[language] != nil
    }

    /// Whether anything can read this language aloud now.
    func hasVoice(_ language: String) -> Bool {
        if offersNaturalVoice(language), models[language] == .ready { return true }
        return systemVoices?[language] != nil
    }

    /// The system's voice for each language code, once listed. Listing them
    /// can block for a long while (it waits on the speech service), so it runs
    /// off the main thread, and gives up after a few seconds.
    private(set) var systemVoices: [String: String]?

    func loadSystemVoices() async {
        guard systemVoices == nil else { return }
        let listing = Task.detached(priority: .userInitiated) { () -> [String: String] in
            var voices: [String: String] = [:]
            for voice in AVSpeechSynthesisVoice.speechVoices() {
                let code = String(voice.language.prefix { $0 != "-" })
                if voices[code] == nil || voice.quality.rawValue > 1 { voices[code] = voice.identifier }
            }
            return voices
        }
        let timeout = Task.detached { try? await Task.sleep(for: .seconds(4)); return [String: String]() }
        let voices = await withTaskGroup(of: [String: String]?.self) { group in
            group.addTask { await listing.value }
            group.addTask { _ = await timeout.value; return nil }
            let first = await group.next() ?? nil
            group.cancelAll()
            return first
        }
        timeout.cancel()
        systemVoices = voices ?? [:]
        if voices == nil {
            // Slow, not failed: take the voices when they come.
            Task { systemVoices = await listing.value }
        }
        #if DEBUG
        if DebugLaunch.noVoice { systemVoices = [:] }
        #endif
    }

    /// Starts downloading the language's Phonon model, if the server offers one.
    func prepare(_ language: String) {
        guard offersNaturalVoice(language), let source = sources[language] else { return }
        switch models[language] {
        case .ready, .downloading: return
        case .failed, nil: break
        }
        models[language] = .downloading(0)
        let directory = Self.modelDirectory(language)
        Task {
            do {
                try await PhononModels.download(from: source, to: directory) { fraction in
                    Task { @MainActor in
                        if case .downloading = Speaker.shared.models[language] {
                            Speaker.shared.models[language] = .downloading(fraction)
                        }
                    }
                }
                models[language] = .ready
            } catch {
                models[language] = .failed
            }
        }
    }

    func speak(_ text: String, language: String, slowly: Bool = false) {
        stop()
        if offersNaturalVoice(language), models[language] == .ready {
            speaking = Task { await speakWithPhonon(text, language: language, slowly: slowly) }
            return
        }
        speakWithSystem(text, language: language, slowly: slowly)
    }

    func stop() {
        speaking?.cancel()
        speaking = nil
        player?.stop()
        synthesizer.stopSpeaking(at: .immediate)
    }

    // MARK: Phonon

    private func speakWithPhonon(_ text: String, language: String, slowly: Bool) async {
        do {
            let phonon = try await phonon(language)
            if player == nil { player = try StreamPlayer() }
            guard let player, !Task.isCancelled else { return }
            player.rate = slowly ? 0.7 : 1
            try await phonon.speak(text) { player.enqueue($0) }
        } catch is CancellationError {
        } catch {
            // A model that won't load falls back to the system's voice.
            models[language] = .failed
            speakWithSystem(text, language: language, slowly: slowly)
        }
    }

    private func phonon(_ language: String) async throws -> Phonon {
        if let phonon = loaded[language] { return phonon }
        #if targetEnvironment(simulator)
        let unit = ComputeUnit.cpu
        #else
        let unit = ComputeUnit.neuralEngine
        #endif
        let normalization = PhononTTS.Language(rawValue: language) ?? PhononTTS.Language.none
        let phonon = try await Phonon.load(models: Self.modelDirectory(language), language: normalization, computeUnit: unit)
        loaded[language] = phonon
        return phonon
    }

    static func modelDirectory(_ language: String) -> URL {
        URL.applicationSupportDirectory.appending(path: "Phonon/\(language)", directoryHint: .isDirectory)
    }

    // MARK: System voices

    private func speakWithSystem(_ text: String, language: String, slowly: Bool) {
        guard let identifier = systemVoices?[language], let voice = AVSpeechSynthesisVoice(identifier: identifier) else { return }
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
        let utterance = AVSpeechUtterance(string: text)
        utterance.voice = voice
        if slowly { utterance.rate = AVSpeechUtteranceDefaultSpeechRate * 0.6 }
        synthesizer.speak(utterance)
    }
}

/// Plays Phonon's audio as it arrives, at normal speed or slower without
/// changing the pitch.
private final class StreamPlayer: @unchecked Sendable {
    private let engine = AVAudioEngine()
    private let node = AVAudioPlayerNode()
    private let pitch = AVAudioUnitTimePitch()
    private let format = AVAudioFormat(standardFormatWithSampleRate: Phonon.sampleRate, channels: 1)!

    var rate: Float {
        get { pitch.rate }
        set { pitch.rate = newValue }
    }

    init() throws {
        try AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
        try AVAudioSession.sharedInstance().setActive(true)
        engine.attach(node)
        engine.attach(pitch)
        engine.connect(node, to: pitch, format: format)
        engine.connect(pitch, to: engine.mainMixerNode, format: format)
        try engine.start()
        node.play()
    }

    deinit {
        node.stop()
        engine.stop()
    }

    func enqueue(_ samples: [Float]) {
        guard !samples.isEmpty,
              let buffer = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: AVAudioFrameCount(samples.count))
        else { return }
        buffer.frameLength = AVAudioFrameCount(samples.count)
        samples.withUnsafeBufferPointer { buffer.floatChannelData![0].update(from: $0.baseAddress!, count: samples.count) }
        if !engine.isRunning { try? engine.start() }
        node.scheduleBuffer(buffer)
        if !node.isPlaying { node.play() }
    }

    func stop() {
        node.stop()
        node.play()
    }
}
