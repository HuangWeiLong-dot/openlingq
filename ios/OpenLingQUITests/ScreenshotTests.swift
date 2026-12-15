import XCTest

/// Walks through every screen and saves a PNG of each to OLQ_SCREENSHOTS_DIR,
/// for the docs. Skipped unless that and a test server are given:
/// TEST_RUNNER_OLQ_SCREENSHOTS_DIR, TEST_RUNNER_OLQ_E2E_SERVER, …_EMAIL, …_PASSWORD.
@MainActor
final class ScreenshotTests: XCTestCase {
    private var directory: URL!
    private var account: [String] = []
    /// The shared test account changes as people read: point these at a lesson
    /// that still has new words, and at a word in lesson 10 that is still new.
    private var finishLesson = "12"
    private var newWord = "tren"
    /// A lesson and a word in it to mine a sentence for.
    private var mineLesson = "19"
    private var mineWord = "rápido"

    override func setUp() async throws {
        continueAfterFailure = true
        let env = ProcessInfo.processInfo.environment
        guard let dir = env["OLQ_SCREENSHOTS_DIR"], let server = env["OLQ_E2E_SERVER"],
              let email = env["OLQ_E2E_EMAIL"], let password = env["OLQ_E2E_PASSWORD"]
        else { throw XCTSkip("No screenshot folder or test server configured") }
        directory = URL(fileURLWithPath: dir)
        finishLesson = env["OLQ_FINISH_LESSON"] ?? finishLesson
        newWord = env["OLQ_NEW_WORD"] ?? newWord
        mineLesson = env["OLQ_MINE_LESSON"] ?? mineLesson
        mineWord = env["OLQ_MINE_WORD"] ?? mineWord
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        account = ["-OLQServer", server, "-OLQEmail", email, "-OLQPassword", password]
        XCUIDevice.shared.appearance = .light
    }

    // Named in the order they run; each can also run alone with -only-testing.
    func test1SignedOut() { signedOutScreens() }
    func test2Main() { mainScreens() }
    func test3Reader() { readerScreens() }
    func test3Finish() { finishedScreen() }
    func test4Vocabulary() { vocabularyScreens() }
    /// Before the review flow, which answers every due card.
    func test5Dark() { darkScreens() }
    func test5Mining() { miningScreens() }
    func test5MiningReview() { clozeScreens() }
    func test6Review() { reviewScreens() }
    func test7Settings() { settingsScreens() }
    func test8French() { frenchScreen() }

    /// The sign-in screen of a server with Google (TEST_RUNNER_OLQ_GOOGLE_SERVER), light and dark.
    func test9Google() throws {
        guard let server = ProcessInfo.processInfo.environment["OLQ_GOOGLE_SERVER"] else {
            throw XCTSkip("No server with Google configured")
        }
        defer { XCUIDevice.shared.appearance = .light }
        for (appearance, name) in [(XCUIDevice.Appearance.light, "47-sign-in-google"), (.dark, "48-sign-in-google-dark")] {
            XCUIDevice.shared.appearance = appearance
            let app = launch(["-OLQReset", "YES"], signIn: false)
            let address = app.textFields["server-address"]
            wait(for: address)
            address.tap()
            address.typeText(server)
            app.buttons["server-continue"].tap()
            wait(for: app.buttons["google"])
            settle()
            shot(name)
        }
    }

    func testIPadReader() {
        let app = launch(["-OLQTab", "library", "-OLQLesson", "10", "-OLQWord", "naranjo"])
        wait(for: app.staticTexts["word-title"])
        settle()
        shot("42-ipad-reader")
    }

    // MARK: Flows

    private func signedOutScreens() {
        var app = launch(["-OLQReset", "YES"], signIn: false)
        let address = app.textFields["server-address"]
        wait(for: address)
        shot("01-server")

        address.tap()
        address.typeText("not a server")
        app.buttons["server-continue"].tap()
        settle()
        shot("02-server-invalid")

        address.tap()
        address.clear()
        address.typeText("localhost:8000")
        app.buttons["server-continue"].tap()
        wait(for: app.textFields["email"])
        settle()
        shot("03-sign-in")

        app = launch(["-OLQPickLanguage", "YES"])
        wait(for: app.navigationBars.firstMatch)
        settle(2)
        shot("04-language-picker")
    }

    private func mainScreens() {
        var app = launch(["-OLQTab", "home"])
        wait(for: app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "Hi ")).firstMatch)
        settle(2)
        shot("05-home")

        app = launch(["-OLQTab", "library"])
        wait(for: row(app, "El zorro"))
        settle()
        shot("06-library")

        app.buttons["import"].tap()
        wait(for: app.textFields["import-title"])
        settle()
        shot("07-import-text")
        app.buttons["Article"].tap()
        settle()
        shot("08-import-article")
        app.buttons["YouTube"].tap()
        settle()
        shot("09-import-youtube")

        app.buttons["Article"].tap()
        let url = app.textFields["import-url"]
        url.tap()
        url.typeText("https://es.wikipedia.org/wiki/Granada")
        app.buttons["import-submit"].tap()
        settle()
        shot("10-library-processing")

        app = launch(["-OLQTab", "library"])
        let book = row(app, "Un verano en Sevilla")
        wait(for: book)
        book.tap()
        wait(for: app.navigationBars["Un verano en Sevilla"])
        settle()
        shot("12-course")

        app.collectionViews.buttons.element(boundBy: 1).tap()
        wait(for: app.buttons["finish-lesson"])
        app.swipeUp(velocity: .fast)
        app.swipeUp(velocity: .fast)
        settle()
        shot("13-reader-chapter-navigation")
    }

    private func readerScreens() {
        // The book's first chapter: a mix of new, learning and known words.
        var app = launch(["-OLQTab", "library", "-OLQLesson", "10"])
        wait(for: app.links[newWord])
        settle()
        shot("14-reader")

        app.links[newWord].firstMatch.tap()
        wait(for: app.staticTexts["word-title"])
        settle(2)
        shot("15-reader-word-new")

        app = launch(["-OLQTab", "library", "-OLQLesson", "10", "-OLQWord", "naranjo"])
        wait(for: app.staticTexts["word-title"])
        settle(2)
        shot("16-reader-word-learning")


        app = launch(["-OLQTab", "library", "-OLQLesson", "3"])
        wait(for: app.links["Watch on YouTube"].exists ? app.links["Watch on YouTube"] : app.buttons["Watch on YouTube"])
        settle()
        shot("18-reader-youtube")

        app = launch(["-OLQTab", "library", "-OLQLesson", "7"])
        wait(for: app.staticTexts["This import failed"])
        settle()
        shot("19-lesson-failed")
    }

    /// Finishes the book's last chapter, so its new words must still be new for the banner to count them.
    private func finishedScreen() {
        let app = launch(["-OLQTab", "library", "-OLQLesson", finishLesson])
        let finish = app.buttons["finish-lesson"]
        wait(for: finish)
        finish.tap()
        wait(for: app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "+")).firstMatch, timeout: 3)
        shot("17-lesson-finished")
    }

    private func vocabularyScreens() {
        let app = launch(["-OLQTab", "vocabulary"])
        wait(for: app.segmentedControls.firstMatch)
        settle()
        shot("20-vocabulary-learning")
        for (index, name) in ["known", "ignored", "all"].enumerated() {
            app.segmentedControls.buttons.element(boundBy: index + 1).tap()
            settle(2)
            shot("2\(index + 1)-vocabulary-\(name)")
        }

        let search = app.searchFields.firstMatch
        search.tap()
        search.typeText("zo")
        settle(2)
        shot("24-vocabulary-search")

        row(app, "zorro").tap()
        wait(for: app.navigationBars["Edit word"])
        settle()
        shot("25-term-edit")
    }

    private func reviewScreens() {
        let app = launch(["-OLQTab", "review"])
        let reveal = app.buttons["reveal"]
        guard reveal.waitForExistence(timeout: 10) else {
            settle()
            shot("28-review-empty")
            return
        }
        settle()
        shot("26-review-front")
        reveal.tap()
        settle()
        shot("27-review-revealed")
        app.buttons["rating-3"].tap()
        while reveal.waitForExistence(timeout: 2) {
            reveal.tap()
            app.buttons["rating-3"].tap()
        }
        settle()
        shot("28-review-done")
    }

    /// Mines a sentence in the reader, for the Fill the gap card.
    private func miningScreens() {
        let app = launch(["-OLQTab", "library", "-OLQLesson", mineLesson, "-OLQWord", mineWord])
        wait(for: app.staticTexts["word-title"])
        settle()
        app.staticTexts["word-title"].swipeUp()
        app.buttons["mine"].tap()
        let translation = app.textFields["mine-translation"]
        wait(for: translation)
        translation.typeText("The neighbours talked fast.")
        settle()
        shot("43-reader-mine-sentence")
        app.buttons["mine-save"].tap()
        let mined = app.descendants(matching: .any)["mined"]
        wait(for: mined)
        // Saving dismisses the keyboard and the sheet drops back to half height.
        app.staticTexts["word-title"].swipeUp()
        settle()
        shot("44-reader-mined")
    }

    /// Answers due cards until a Fill the gap card comes up, then checks it and adds a sentence of one's own.
    private func clozeScreens() {
        let app = launch(["-OLQTab", "review"])
        let reveal = app.buttons["reveal"]
        let cloze = app.staticTexts["cloze"]
        while reveal.waitForExistence(timeout: 5), !cloze.exists {
            reveal.tap()
            app.buttons["rating-3"].tap()
        }
        wait(for: cloze)
        settle()
        shot("45-review-cloze")
        reveal.tap()
        settle()
        shot("46-review-cloze-checked")

        let own = app.textFields["own-sentence"]
        own.tap()
        own.typeText("Hola, buenos días.")
        app.buttons["own-add"].tap()
        wait(for: app.staticTexts["own-error"])
        let word = app.staticTexts["cloze-word"].label
        // The field keeps focus, with the cursor at the end.
        own.clear()
        own.typeText("Hoy todo va \(word).")
        app.buttons["own-add"].tap()
        wait(for: app.descendants(matching: .any)["own-added"])

        // Without its sentence the card turns back into a flashcard.
        app.buttons["remove-sentence"].tap()
        settle()
        XCTAssertFalse(cloze.exists)
        app.buttons["rating-3"].tap()
    }

    private func settingsScreens() {
        var app = launch(["-OLQTab", "settings"])
        wait(for: app.buttons["Documentation"])
        settle()
        shot("29-settings")

        app.buttons["Sign out"].firstMatch.tap()
        settle()
        shot("30-sign-out-confirmation")

        app = launch(["-OLQTab", "settings"])
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "I'm learning")).firstMatch.tap()
        settle(2)
        shot("31-settings-language")

        app = launch(["-OLQTab", "settings"])
        app.buttons["Documentation"].tap()
        settle(5)
        shot("32-settings-docs")
    }

    private func darkScreens() {
        XCUIDevice.shared.appearance = .dark
        defer { XCUIDevice.shared.appearance = .light }

        var app = launch(["-OLQTab", "home"])
        settle(4)
        shot("34-home-dark")
        app = launch(["-OLQTab", "library"])
        wait(for: row(app, "El zorro"))
        settle()
        shot("35-library-dark")
        app = launch(["-OLQTab", "library", "-OLQLesson", "10"])
        wait(for: app.links[newWord])
        settle()
        shot("36-reader-dark")
        app = launch(["-OLQTab", "library", "-OLQLesson", "10", "-OLQWord", "naranjo"])
        wait(for: app.staticTexts["word-title"])
        settle(2)
        shot("37-reader-word-dark")
        app = launch(["-OLQTab", "vocabulary"])
        wait(for: app.segmentedControls.firstMatch)
        settle()
        shot("38-vocabulary-dark")
        app = launch(["-OLQTab", "review", "-OLQReveal", "YES"])
        settle(4)
        shot("39-review-dark")
        app = launch(["-OLQTab", "settings"])
        settle(2)
        shot("40-settings-dark")
    }

    private func frenchScreen() {
        _ = launch(["-OLQTab", "home", "-AppleLanguages", "(fr)", "-AppleLocale", "fr_FR"])
        settle(4)
        shot("41-home-fr")
    }

    // MARK: Helpers

    private func launch(_ arguments: [String], signIn: Bool = true) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = (signIn ? account : []) + arguments
        app.launch()
        return app
    }

    private func row(_ app: XCUIApplication, _ prefix: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", prefix)).firstMatch
    }

    private func wait(for element: XCUIElement, timeout: TimeInterval = 15, required: Bool = true) {
        let found = element.waitForExistence(timeout: timeout)
        if required { XCTAssertTrue(found, "Missing \(element)") }
    }

    /// Lets sheets finish presenting and lists finish loading.
    private func settle(_ seconds: UInt32 = 1) {
        sleep(seconds)
    }

    private func shot(_ name: String) {
        let url = directory.appending(path: name + ".png")
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: url)
    }
}

private extension XCUIElement {
    func clear() {
        guard let text = value as? String, !text.isEmpty else { return }
        typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: text.count))
    }
}
