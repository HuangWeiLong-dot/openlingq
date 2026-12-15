import AVFoundation
import Foundation
import Testing
@testable import OpenLingQ

/// Streams a real lesson recording with the API token. Runs only against a
/// test server: TEST_RUNNER_OLQ_E2E_SERVER, …_EMAIL, …_PASSWORD and …_AUDIO_LESSON.
struct AudioStreamingTests {
    private static let env = ProcessInfo.processInfo.environment

    @Test(.enabled(if: env["OLQ_E2E_AUDIO_LESSON"] != nil))
    func streamsWithTheToken() async throws {
        let server = try #require(Self.env["OLQ_E2E_SERVER"].flatMap(ServerAddress.normalize))
        let lesson = try #require(Self.env["OLQ_E2E_AUDIO_LESSON"].flatMap(Int.init))
        let signedIn = try await APIClient(server: server).signIn(
            email: Self.env["OLQ_E2E_EMAIL"] ?? "", password: Self.env["OLQ_E2E_PASSWORD"] ?? "", deviceName: "Audio test"
        )
        let client = APIClient(server: server, token: signedIn.token)
        defer { Task { try? await client.data(.delete("sessions/current")) } }

        let asset = AudioController.asset(url: client.audioURL(lesson: lesson), token: client.token)
        #expect(try await asset.load(.isPlayable))
        #expect(try await asset.load(.duration).seconds > 1)

        let anonymous = AudioController.asset(url: client.audioURL(lesson: lesson), token: nil)
        let playableWithoutToken = try? await anonymous.load(.isPlayable)
        #expect(playableWithoutToken != true)
    }
}
