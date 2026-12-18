import XCTest

/// Reads English aloud in a guided listening exercise and in the reader, for a
/// look at which voice spoke. Opt-in, against a server that ran
/// `speech:download en` (so it offers the English Core ML bundle):
/// TEST_RUNNER_OLQ_E2E_SERVER, …_EMAIL and …_PASSWORD as for GuidedTests, plus
/// TEST_RUNNER_OLQ_PHONON_COURSE (a guided course whose listening exercises
/// are in English) and TEST_RUNNER_OLQ_PHONON_LESSON (the id of an English
/// lesson in the library) with TEST_RUNNER_OLQ_PHONON_WORD (a word in it).
///
/// The app logs each utterance Phonon speaks, with its voice: watch
/// `xcrun simctl spawn <device> log stream --predicate 'subsystem == "com.openlingq.app"'`
/// for "Phonon spoke en with Hadley".
@MainActor
final class PhononTests: XCTestCase {
    private var account: [String] = []
    private var course = ""
    private var lesson = ""
    private var word = ""

    override func setUp() async throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        guard let server = env["OLQ_E2E_SERVER"], let email = env["OLQ_E2E_EMAIL"], let password = env["OLQ_E2E_PASSWORD"],
              let course = env["OLQ_PHONON_COURSE"], let lesson = env["OLQ_PHONON_LESSON"], let word = env["OLQ_PHONON_WORD"]
        else {
            throw XCTSkip("No server with an English Phonon bundle configured")
        }
        // Signed out first, so the app signs in to this server, not one it knew.
        account = ["-OLQReset", "YES", "-OLQServer", server, "-OLQEmail", email, "-OLQPassword", password]
        (self.course, self.lesson, self.word) = (course, lesson, word)
    }

    func testListeningAndTheReaderSpeakEnglish() {
        let app = XCUIApplication()
        app.launchArguments = account + ["-OLQTab", "home", "-OLQGuided", course]
        app.launch()
        let next = app.buttons["path-next"]
        XCTAssertTrue(next.waitForExistence(timeout: 15), "The course has no lesson left to play")
        next.tap()
        let player = GuidedPlayer(app: app)
        player.beginIfAsked()

        // The button shows once a voice can read: the system's, or Phonon's
        // once its bundle is in. Listen a few times while it gets ready.
        let listen = app.buttons["listen"]
        XCTAssertTrue(listen.waitForExistence(timeout: 60), "No listening exercise with a voice")
        for _ in 0..<3 {
            sleep(5)
            listen.tap()
        }
        sleep(5)
        app.buttons["listen-slowly"].tap()
        sleep(5)
        app.buttons["player-quit"].tap()
        app.terminate()

        app.launchArguments = account + ["-OLQTab", "library", "-OLQLesson", lesson, "-OLQWord", word]
        app.launch()
        XCTAssertTrue(app.staticTexts["word-title"].waitForExistence(timeout: 20))
        sleep(5)
        let say = app.buttons["Listen"]
        XCTAssertTrue(say.exists)
        say.tap()
        sleep(5)
    }
}
