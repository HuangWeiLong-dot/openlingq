import AVFoundation
import Foundation
import Observation

/// Records the learner saying a sentence and transcribes it on the device
/// with Voz. The recording never leaves the phone: only the text is sent.
@MainActor @Observable
final class SpeechRecorder {
    enum Step: Equatable {
        case idle
        case recording
        case downloading(Double)
        case transcribing
        case heard(String)
        /// No microphone, permission refused, or nothing could be heard.
        case failed
    }

    private(set) var step: Step = .idle
    @ObservationIgnored private var recorder: AVAudioRecorder?

    /// Whether speaking exercises can be answered on this device and server.
    static func isAvailable(language: String, instance: Instance) -> Bool {
        instance.runsOnDeviceModels && OnDevice.canTranscribe(language)
    }

    func start() async {
        guard await AVAudioApplication.requestRecordPermission() else {
            step = .failed
            return
        }
        do {
            Speaker.shared.stop()
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.playAndRecord, mode: .default, options: [.defaultToSpeaker])
            try session.setActive(true)
            let url = FileManager.default.temporaryDirectory.appending(path: "speak-\(UUID().uuidString).wav")
            let settings: [String: Any] = [
                AVFormatIDKey: kAudioFormatLinearPCM,
                AVSampleRateKey: 16_000,
                AVNumberOfChannelsKey: 1,
                AVLinearPCMBitDepthKey: 16,
                AVLinearPCMIsFloatKey: false,
            ]
            let recorder = try AVAudioRecorder(url: url, settings: settings)
            guard recorder.record() else {
                step = .failed
                return
            }
            self.recorder = recorder
            step = .recording
        } catch {
            step = .failed
        }
    }

    /// Stops recording and returns what Voz heard, or nil.
    func stop(instance: Instance) async -> String? {
        guard let recorder else { return nil }
        recorder.stop()
        self.recorder = nil
        let url = recorder.url
        defer { try? FileManager.default.removeItem(at: url) }
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)

        OnDevice.configure(instance)
        step = OnDevice.isVozDownloaded ? .transcribing : .downloading(0)
        let (updates, continuation) = AsyncStream.makeStream(of: Transcriber.Phase.self, bufferingPolicy: .bufferingNewest(1))
        let watcher = Task { @MainActor in
            for await update in updates {
                switch update {
                case .downloading(let fraction): self.step = .downloading(fraction)
                case .transcribing: self.step = .transcribing
                }
            }
        }
        defer {
            continuation.finish()
            watcher.cancel()
        }
        do {
            let words = try await Transcriber.shared.transcribe(url) { continuation.yield($0) }
            let text = words.map(\.text).joined(separator: " ")
                .replacingOccurrences(of: "  ", with: " ")
                .trimmingCharacters(in: .whitespacesAndNewlines)
            step = text.isEmpty ? .failed : .heard(text)
            return text.isEmpty ? nil : text
        } catch {
            step = .failed
            return nil
        }
    }

    func cancel() {
        recorder?.stop()
        recorder = nil
    }
}
