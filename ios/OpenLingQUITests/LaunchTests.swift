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
        dismissSavePasswordPrompt(until: lesson)
        XCTAssertTrue(lesson.isHittable, "The save password prompt still covers the library")
        lesson.tap()

        let word = app.links["hambriento"].firstMatch
        XCTAssertTrue(word.waitForExistence(timeout: 10))
        // A tap on a word of the text, right after the lesson opens, is sometimes lost.
        let title = app.staticTexts["word-title"]
        for _ in 0..<3 where !title.exists {
            word.tap()
            _ = title.waitForExistence(timeout: 5)
        }
        XCTAssertTrue(title.exists, "Tapping a word doesn't open its sheet")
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

        // The lesson db:seed gives the account.
        let lesson = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "El zorro y las uvas")).firstMatch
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

    /// "Continue with Google" shows only for servers with Google, and closing the
    /// browser session shows no error. Needs TEST_RUNNER_OLQ_GOOGLE_SERVER (with
    /// Google) and TEST_RUNNER_OLQ_E2E_SERVER (without). It never signs in to Google.
    func testGoogleButtonFollowsTheServer() throws {
        let env = ProcessInfo.processInfo.environment
        guard let google = env["OLQ_GOOGLE_SERVER"], let plain = env["OLQ_E2E_SERVER"] else {
            throw XCTSkip("No servers with and without Google configured")
        }
        var app = openSignIn(plain)
        XCTAssertFalse(app.buttons["google"].exists)

        app = openSignIn(google)
        let button = app.buttons["google"]
        XCTAssertTrue(button.waitForExistence(timeout: 5))
        button.tap()

        // iOS asks before opening the browser session; cancelling it is not an error.
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let cancel = springboard.buttons["Cancel"]
        XCTAssertTrue(cancel.waitForExistence(timeout: 10))
        cancel.tap()
        let enabled = expectation(for: NSPredicate(format: "isEnabled == true"), evaluatedWith: button)
        wait(for: [enabled], timeout: 5)
        XCTAssertFalse(app.images["exclamationmark.triangle"].exists)
        XCTAssertTrue(app.textFields["email"].exists)
    }

    private func openSignIn(_ server: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ["-OLQReset", "YES"]
        app.launch()
        let address = app.textFields["server-address"]
        XCTAssertTrue(address.waitForExistence(timeout: 10))
        address.tap()
        address.typeText(server)
        app.buttons["server-continue"].tap()
        XCTAssertTrue(app.textFields["email"].waitForExistence(timeout: 15))
        return app
    }

    /// iOS offers to save the password after signing in, in the app or in SpringBoard, and
    /// sometimes only seconds later: dismiss it until the element under it can be tapped.
    private func dismissSavePasswordPrompt(until element: XCUIElement, timeout: TimeInterval = 20) {
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let deadline = Date().addingTimeInterval(timeout)
        while !element.isHittable, Date() < deadline {
            for host in [XCUIApplication(), springboard] {
                let notNow = host.buttons["Not Now"]
                if notNow.exists, notNow.isHittable { notNow.tap() }
            }
            Thread.sleep(forTimeInterval: 0.5)
        }
    }
}
