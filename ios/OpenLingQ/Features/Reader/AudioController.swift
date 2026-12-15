import AVFoundation
import Observation

/// Plays a lesson's recording, which needs the API token to download.
@MainActor @Observable
final class AudioController {
    private(set) var isPlaying = false
    private(set) var currentMs = 0
    private(set) var rate: Float = 1
    @ObservationIgnored private let player: AVPlayer
    @ObservationIgnored private var observer: Any?

    static let rates: [Float] = [0.75, 1, 1.25]

    init(url: URL, token: String?) {
        player = AVPlayer(playerItem: AVPlayerItem(asset: Self.asset(url: url, token: token)))
        player.automaticallyWaitsToMinimizeStalling = true
        observer = player.addPeriodicTimeObserver(forInterval: CMTime(value: 1, timescale: 10), queue: .main) { [weak self] time in
            MainActor.assumeIsolated {
                guard let self else { return }
                self.currentMs = Int(time.seconds * 1000)
                self.isPlaying = self.player.timeControlStatus != .paused
            }
        }
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
    }

    /// The recording, downloaded with the API token: AVPlayer has no other way to send it.
    nonisolated static func asset(url: URL, token: String?) -> AVURLAsset {
        var headers = ["Accept": "*/*"]
        if let token { headers["Authorization"] = "Bearer \(token)" }
        return AVURLAsset(url: url, options: ["AVURLAssetHTTPHeaderFieldsKey": headers])
    }

    func toggle() {
        if isPlaying {
            player.pause()
        } else {
            try? AVAudioSession.sharedInstance().setActive(true)
            player.playImmediately(atRate: rate)
        }
        isPlaying.toggle()
    }

    func skip(seconds: Double) {
        let target = max(0, player.currentTime().seconds + seconds)
        player.seek(to: CMTime(seconds: target, preferredTimescale: 600))
    }

    func play(fromMs ms: Int) {
        player.seek(to: CMTime(value: CMTimeValue(ms), timescale: 1000), toleranceBefore: .zero, toleranceAfter: .zero)
        currentMs = ms
        if !isPlaying { toggle() }
    }

    func cycleRate() {
        let index = Self.rates.firstIndex(of: rate) ?? 1
        rate = Self.rates[(index + 1) % Self.rates.count]
        if isPlaying { player.rate = rate }
    }

    func pause() {
        player.pause()
        isPlaying = false
    }
}
