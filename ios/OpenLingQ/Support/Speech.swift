import AVFoundation
import Foundation
import Observation
import os
import PhononTTS

/// Reads text aloud for the guided courses and the reader. Gradium's Phonon
/// runs on the device where the server offers a Core ML bundle for the
/// language (downloaded the first time, never shipped in the app), with the
/// voice the server names; otherwise the system's voices speak. Where neither
/// has a voice, `hasVoice` is false and the player shows the meaning instead.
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

    /// Where the server serves each language's Phonon bundle, and its voice.
    @ObservationIgnored private var sources: [String: PhononModel] = [:]
    @ObservationIgnored private var loaded: [String: Phonon] = [:]
    @ObservationIgnored private var player: StreamPlayer?
    @ObservationIgnored private var speaking: Task<Void, Never>?
    @ObservationIgnored private let synthesizer = AVSpeechSynthesizer()
    private static let log = Logger(subsystem: "com.openlingq.app", category: "speech")

    private var naturalVoices: Bool {
        UserDefaults.standard.object(forKey: Self.naturalVoicesKey) as? Bool ?? true
    }

    /// Takes the server's Phonon models, by language code.
    func configure(models new: [String: PhononModel]) {
        for (language, model) in sources where new[language] != model {
            // Another server or another voice: check the bundle and load it afresh.
            loaded[language] = nil
            models[language] = nil
        }
        sources = new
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
        #if DEBUG
        if DebugLaunch.noVoice {
            systemVoices = [:]
            return
        }
        #endif
        let listing = Task.detached(priority: .userInitiated) { () -> [String: String] in
            var voices: [String: String] = [:]
            for voice in AVSpeechSynthesisVoice.speechVoices() {
                let code = String(voice.language.prefix { $0 != "-" })
                if voices[code] == nil || voice.quality.rawValue > 1 { voices[code] = voice.identifier }
            }
            return voices
        }
        // Slow, not failed: take the voices whenever they come.
        Task { systemVoices = await listing.value }
        // Waiting on the listing itself can't time out (it doesn't stop when
        // cancelled), so look for its result for a few seconds.
        for _ in 0..<40 where systemVoices == nil {
            try? await Task.sleep(for: .milliseconds(100))
        }
        if systemVoices == nil { systemVoices = [:] }
    }

    /// Starts downloading the language's Phonon bundle, if the server offers one.
    /// `bundle.json` is checked each time the app starts using a language: a new
    /// export replaces the files, an unchanged one keeps them.
    func prepare(_ language: String) {
        guard offersNaturalVoice(language), let source = sources[language] else {
            Self.log.notice("No Phonon bundle for \(language, privacy: .public) (offered: \(self.sources.keys.sorted(), privacy: .public), on: \(self.naturalVoices))")
            return
        }
        switch models[language] {
        case .ready, .downloading: return
        case .failed, nil: break
        }
        models[language] = .downloading(0)
        let directory = Self.modelDirectory(language)
        Task {
            do {
                try await PhononModels.download(from: source.bundle, to: directory) { fraction in
                    Task { @MainActor in
                        if case .downloading = Speaker.shared.models[language] {
                            Speaker.shared.models[language] = .downloading(fraction)
                        }
                    }
                }
                Self.log.notice("Phonon bundle for \(language, privacy: .public) is ready")
                models[language] = .ready
            } catch {
                // Offline, a bundle already downloaded still speaks.
                let installed = PhononModels.isInstalled(at: directory)
                Self.log.error("Phonon bundle for \(language, privacy: .public) didn't download: \(String(describing: error), privacy: .public)")
                models[language] = installed ? .ready : .failed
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
            let stats = try await phonon.speak(text) { player.enqueue($0) }
            Self.log.notice("Phonon spoke \(language, privacy: .public) with \(phonon.voice, privacy: .public): \(stats.audioSeconds, format: .fixed(precision: 1)) s of audio")
        } catch is CancellationError {
        } catch {
            // A model that won't load falls back to the system's voice.
            Self.log.error("Phonon couldn't speak \(language, privacy: .public): \(String(describing: error), privacy: .public)")
            models[language] = .failed
            speakWithSystem(text, language: language, slowly: slowly)
        }
    }

    private func phonon(_ language: String) async throws -> Phonon {
        if let phonon = loaded[language] { return phonon }
        guard let voice = sources[language]?.voice else { throw PhononError(description: "no Phonon model for \(language)") }
        let phonon = try await Self.load(Self.modelDirectory(language), language: language, voice: voice)
        loaded[language] = phonon
        return phonon
    }

    /// Loads a downloaded bundle and switches to the server's voice. A bundle
    /// holds many voices, sorted, so the first one isn't the course's; a bundle
    /// without that voice doesn't speak at all rather than in another voice.
    nonisolated static func load(_ directory: URL, language: String, voice: String) async throws -> Phonon {
        #if targetEnvironment(simulator)
        let unit = ComputeUnit.cpu
        #else
        let unit = ComputeUnit.neuralEngine
        #endif
        let normalization = PhononTTS.Language(rawValue: language) ?? PhononTTS.Language.none
        let phonon = try await Phonon.load(models: directory, language: normalization, computeUnit: unit)
        guard phonon.voices.contains(voice) else {
            throw PhononError(description: "the \(language) bundle has no voice \(voice)")
        }
        if phonon.voice != voice { try await phonon.setVoice(voice) }
        return phonon
    }

    static func modelDirectory(_ language: String) -> URL {
        URL.applicationSupportDirectory.appending(path: "Phonon/\(language)", directoryHint: .isDirectory)
    }

    // MARK: System voices

    private func speakWithSystem(_ text: String, language: String, slowly: Bool) {
        // Until the voices are listed, the language's default voice will do.
        let voice = systemVoices.map { $0[language].flatMap(AVSpeechSynthesisVoice.init(identifier:)) } ?? AVSpeechSynthesisVoice(language: language)
        guard let voice else { return }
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
