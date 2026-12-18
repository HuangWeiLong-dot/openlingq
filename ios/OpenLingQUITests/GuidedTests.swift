import XCTest

/// Plays a guided lesson through the screens, against a test server with the
/// seeded account: TEST_RUNNER_OLQ_E2E_SERVER, …_EMAIL and …_PASSWORD, and
/// optionally TEST_RUNNER_OLQ_GUIDED_COURSE (default es-en).
@MainActor
final class GuidedTests: XCTestCase {
    private var account: [String] = []
    private var course = "es-en"

    override func setUp() async throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        guard let server = env["OLQ_E2E_SERVER"], let email = env["OLQ_E2E_EMAIL"], let password = env["OLQ_E2E_PASSWORD"] else {
            throw XCTSkip("No test server configured")
        }
        // Signed out first, so the app signs in to this server, not one it knew.
        account = ["-OLQReset", "YES", "-OLQServer", server, "-OLQEmail", email, "-OLQPassword", password]
        course = env["OLQ_GUIDED_COURSE"] ?? course
    }

    /// Opens the course from Home, plays its next lesson to the end, with the
    /// retry round, and comes back to the path.
    func testPlayALesson() {
        let app = XCUIApplication()
        app.launchArguments = account + ["-OLQTab", "home"]
        app.launch()

        let browse = app.buttons["home-guided-browse"]
        let start = app.buttons["home-guided-start"]
        XCTAssertTrue(browse.waitForExistence(timeout: 15) || start.exists, "Home has no guided courses section")
        (browse.exists ? browse : start).tap()
        let courseRow = app.buttons["course-\(course)"]
        XCTAssertTrue(courseRow.waitForExistence(timeout: 10))
        courseRow.tap()

        let next = app.buttons["path-next"]
        XCTAssertTrue(next.waitForExistence(timeout: 10), "The course has no lesson left to play")
        next.tap()

        let player = GuidedPlayer(app: app)
        let played = player.playToTheEnd()
        XCTAssertGreaterThan(played, 0)
        XCTAssertTrue(app.staticTexts["results-title"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.descendants(matching: .any)["results-xp"].exists)

        app.buttons["results-close"].tap()
        XCTAssertTrue(app.buttons["path-next"].waitForExistence(timeout: 10) || app.staticTexts["You finished every lesson of this course."].exists)
    }

    /// Leaving a lesson half way and opening it again carries on where it was.
    func testCarryOnAfterLeaving() {
        let app = XCUIApplication()
        app.launchArguments = account + ["-OLQTab", "home", "-OLQGuided", course]
        app.launch()
        let next = app.buttons["path-next"]
        XCTAssertTrue(next.waitForExistence(timeout: 15))
        next.tap()

        let player = GuidedPlayer(app: app)
        player.beginIfAsked()
        player.answerCurrent()
        player.goOn()
        XCTAssertTrue(player.progress.waitForExistence(timeout: 5))
        let label = player.progress.label
        app.buttons["player-quit"].tap()

        XCTAssertTrue(next.waitForExistence(timeout: 10))
        next.tap()
        XCTAssertTrue(player.progress.waitForExistence(timeout: 15))
        XCTAssertFalse(app.buttons["player-begin"].exists, "A lesson carried on shows its intro again")
        XCTAssertEqual(player.progress.label, label)
        app.buttons["player-quit"].tap()
    }
}

/// Answers whatever exercise is on screen, not always rightly: wrong answers
/// come back in the retry round, which this plays too.
@MainActor
struct GuidedPlayer {
    let app: XCUIApplication

    var progress: XCUIElement { app.descendants(matching: .any)["player-progress"] }
    var results: XCUIElement { app.staticTexts["results-title"] }

    func beginIfAsked() {
        let begin = app.buttons["player-begin"]
        if begin.waitForExistence(timeout: 10) { begin.tap() }
    }

    /// Plays until the results show. Returns how many exercises it answered.
    @discardableResult
    func playToTheEnd(limit: Int = 60, before: (String) -> Void = { _ in }, after: (String) -> Void = { _ in }) -> Int {
        beginIfAsked()
        var count = 0
        while count < limit {
            guard progress.waitForExistence(timeout: 10) else { break }
            let type = currentType()
            before(type)
            answerCurrent()
            after(type)
            goOn()
            count += 1
            if results.waitForExistence(timeout: 2) { break }
        }
        return count
    }

    /// The type of the exercise on screen, from what it shows.
    func currentType() -> String {
        if app.buttons.matching(identifierPrefix: "match-word-").firstMatch.exists { return "match" }
        if app.staticTexts["speak-text"].exists { return "speak" }
        if app.buttons["listen-slowly"].exists || app.staticTexts["listen-meaning"].exists { return "listen" }
        if app.descendants(matching: .any)["gap-text"].exists { return "gap" }
        if app.buttons.matching(identifierPrefix: "tile-").firstMatch.exists { return "build" }
        if app.textFields["answer-field"].exists || app.textViews["answer-field"].exists { return "translate" }
        return "choose"
    }

    func answerCurrent() {
        switch currentType() {
        case "listen", "speak":
            app.buttons["player-skip"].tap()
            return
        case "match":
            match()
            return
        case "build":
            let tiles = app.buttons.matching(identifierPrefix: "tile-")
            for index in 0..<min(2, tiles.count) { tiles.element(boundBy: index).tap() }
        default:
            let choice = app.buttons["choice-0"]
            if choice.exists {
                choice.tap()
            } else {
                answerField.tap()
                answerField.typeText("hola")
            }
        }
        app.buttons["player-check"].tap()
    }

    var answerField: XCUIElement {
        app.textFields["answer-field"].exists ? app.textFields["answer-field"] : app.textViews["answer-field"]
    }

    /// Tries each word with each meaning until all are matched.
    func match() {
        let words = app.buttons.matching(identifierPrefix: "match-word-")
        let meanings = app.buttons.matching(identifierPrefix: "match-meaning-")
        for w in 0..<words.count {
            let word = words.element(boundBy: w)
            for m in 0..<meanings.count {
                guard word.isEnabled else { break }
                let meaning = meanings.element(boundBy: m)
                guard meaning.isEnabled else { continue }
                word.tap()
                meaning.tap()
            }
        }
    }

    /// Waits for the verdict and goes on.
    func goOn() {
        let next = app.buttons["player-continue"]
        if next.waitForExistence(timeout: 10) { next.tap() }
    }
}

extension XCUIElementQuery {
    func matching(identifierPrefix prefix: String) -> XCUIElementQuery {
        matching(NSPredicate(format: "identifier BEGINSWITH %@", prefix))
    }
}
