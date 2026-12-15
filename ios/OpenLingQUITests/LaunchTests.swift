import XCTest

@MainActor
final class LaunchTests: XCTestCase {
    override func setUp() async throws {
        continueAfterFailure = false
    }

    /// A fresh install starts on the server screen.
    func testLaunchShowsTheServerScreen() {
        let app = XCUIApplication()
        app.launchArguments = ["-OLQReset", "YES"]
        app.launch()

        let address = app.textFields["server-address"]
        XCTAssertTrue(address.waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["server-continue"].exists)
        XCTAssertFalse(app.buttons["server-continue"].isEnabled)

        address.tap()
        address.typeText("localhost:8000")
        XCTAssertTrue(app.buttons["server-continue"].isEnabled)
    }

    /// Signs in through the UI and reads a word, when a test server is given:
    /// TEST_RUNNER_OLQ_E2E_SERVER, TEST_RUNNER_OLQ_E2E_EMAIL and TEST_RUNNER_OLQ_E2E_PASSWORD.
    func testSignInAndSaveAWord() throws {
        let env = ProcessInfo.processInfo.environment
        guard let server = env["OLQ_E2E_SERVER"], let email = env["OLQ_E2E_EMAIL"], let password = env["OLQ_E2E_PASSWORD"] else {
            throw XCTSkip("No test server configured")
        }
        let app = XCUIApplication()
        app.launchArguments = ["-OLQReset", "YES", "-OLQTab", "library"]
        app.launch()

        let address = app.textFields["server-address"]
        XCTAssertTrue(address.waitForExistence(timeout: 10))
        address.tap()
        address.typeText(server)
        app.buttons["server-continue"].tap()

        let emailField = app.textFields["email"]
        XCTAssertTrue(emailField.waitForExistence(timeout: 10))
        emailField.tap()
        emailField.typeText(email)
        let passwordField = app.secureTextFields["password"]
        passwordField.tap()
        passwordField.typeText(password)
        app.buttons["sign-in"].tap()

        let lesson = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "El zorro y las uvas")).firstMatch
        XCTAssertTrue(lesson.waitForExistence(timeout: 15))
        dismissSavePasswordPrompt()
        let hittable = expectation(for: NSPredicate(format: "isHittable == true"), evaluatedWith: lesson)
        wait(for: [hittable], timeout: 10)
        lesson.tap()

        let word = app.links["hambriento"].firstMatch
        XCTAssertTrue(word.waitForExistence(timeout: 10))
        word.tap()

        XCTAssertTrue(app.staticTexts["word-title"].waitForExistence(timeout: 5))
        app.buttons["status-learning"].tap()
        XCTAssertTrue(app.buttons["status-learning"].isSelected)
        app.buttons["status-known"].tap()
        XCTAssertTrue(app.buttons["status-known"].isSelected)
    }

    /// Finishes a lesson and answers a review card, against the test server.
    func testFinishALessonAndReview() throws {
        let env = ProcessInfo.processInfo.environment
        guard let server = env["OLQ_E2E_SERVER"], let email = env["OLQ_E2E_EMAIL"], let password = env["OLQ_E2E_PASSWORD"] else {
            throw XCTSkip("No test server configured")
        }
        let app = XCUIApplication()
        app.launchArguments = ["-OLQReset", "YES", "-OLQServer", server, "-OLQEmail", email, "-OLQPassword", password, "-OLQTab", "library"]
        app.launch()

        let lesson = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Prueba de lectura")).firstMatch
        XCTAssertTrue(lesson.waitForExistence(timeout: 15))
        lesson.tap()

        let finish = app.buttons["finish-lesson"]
        XCTAssertTrue(finish.waitForExistence(timeout: 10))
        finish.tap()
        let known = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "+")).firstMatch
        XCTAssertTrue(known.waitForExistence(timeout: 5))

        app.navigationBars.buttons.firstMatch.tap()
        app.tabBars.buttons.element(boundBy: 3).tap()
        let reveal = app.buttons["reveal"]
        if reveal.waitForExistence(timeout: 10) {
            reveal.tap()
            app.buttons["rating-3"].tap()
        }
    }

    /// iOS offers to save the password after signing in; it may show in the app or in SpringBoard.
    private func dismissSavePasswordPrompt() {
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        for host in [XCUIApplication(), springboard] {
            let notNow = host.buttons["Not Now"]
            if notNow.waitForExistence(timeout: 3) {
                notNow.tap()
                return
            }
        }
    }
}
