# OpenLingQ for iOS

The native iPhone and iPad app: read lessons with tappable, colour-coded words,
look words up, review them with flashcards, and keep working offline. SwiftUI,
iOS 18+, Swift 6. Its one dependency is Desert Ant Labs'
[on-device models](https://github.com/Desert-Ant-Labs/desert-ant-core): Voz
transcribes a recording before it's uploaded (the 337 MB model downloads on
first use), Tongue suggests a pasted text's language. Both can be turned off in
Settings, or for every user with the server's `desertant.enabled`. It talks to any OpenLingQ
server, cloud or self-hosted, through the API described in
[`web/api/openapi.yaml`](../web/api/openapi.yaml).

## Layout

```
ios/
├── project.yml              XcodeGen spec (the .xcodeproj is generated, not committed)
├── OpenLingQ/
│   ├── App/                 entry point, root view and tabs, sign-in state, debug launch arguments
│   ├── API/                 API client, JSON coding, server address normalization
│   ├── Models/              the API's types
│   ├── Store/               session, Keychain, disk cache, offline write queue, connectivity
│   ├── Features/            Onboarding, Home, Library, Reader, Vocabulary, Review, Settings
│   ├── Support/             tokenizer, theme colours, shared views
│   └── Resources/           asset catalog and Localizable.xcstrings (en, fr, es)
├── OpenLingQTests/          unit tests (tokenizer, decoding real payloads, offline queue, addresses)
└── OpenLingQUITests/        UI tests (launch smoke test, optional end-to-end sign-in)
```

## Build

You need Xcode 26 or later and [XcodeGen](https://github.com/yonaskolb/XcodeGen):

```sh
brew install xcodegen
cd ios
xcodegen generate
open OpenLingQ.xcodeproj
```

Run `xcodegen generate` again whenever you add or remove files.

### Run in the simulator

Pick an iPhone simulator in Xcode and press Run (⌘R). Or from the terminal:

```sh
xcodebuild -project OpenLingQ.xcodeproj -scheme OpenLingQ \
  -destination 'platform=iOS Simulator,name=iPhone 17' -derivedDataPath build build
xcrun simctl boot "iPhone 17"
xcrun simctl install booted build/Build/Products/Debug-iphonesimulator/OpenLingQ.app
xcrun simctl launch booted com.openlingq.app
```

The simulator shares your Mac's network, so a server started with
`docker compose up` in `web/` is reachable at `localhost:8000`.

### Tests

```sh
xcodebuild test -project OpenLingQ.xcodeproj -scheme OpenLingQ \
  -destination 'platform=iOS Simulator,name=iPhone 17' -derivedDataPath build
```

The end-to-end UI test signs in through the screens and saves a word. It is
skipped unless you point it at a server with the seeded account:

```sh
TEST_RUNNER_OLQ_E2E_SERVER=localhost:8000 \
TEST_RUNNER_OLQ_E2E_EMAIL=… TEST_RUNNER_OLQ_E2E_PASSWORD=… \
xcodebuild test … -only-testing:OpenLingQUITests
```

Set `TEST_RUNNER_OLQ_GOOGLE_SERVER` to a server with Google sign-in turned on
(and `TEST_RUNNER_OLQ_E2E_SERVER` to one without) to check that "Continue with
Google" shows only where it should; it never signs in to Google. The screenshot
test uses the same variable for the sign-in screen with Google.

### Screenshots

`OpenLingQUITests/ScreenshotTests.swift` walks through every screen and saves
the PNGs in `docs/screenshots/ios/`. It needs a server with the seeded account,
the book and lessons those screens open, and some words due for review:

```sh
xcrun simctl status_bar booted override --time 9:41 --batteryState charged --batteryLevel 100 --wifiBars 3 --cellularBars 4
TEST_RUNNER_OLQ_SCREENSHOTS_DIR=/tmp/olq-shots TEST_RUNNER_OLQ_E2E_SERVER=localhost:8000 \
TEST_RUNNER_OLQ_E2E_EMAIL=… TEST_RUNNER_OLQ_E2E_PASSWORD=… \
xcodebuild test … -only-testing:OpenLingQUITests/ScreenshotTests
pngquant --quality=70-90 --force --ext .png /tmp/olq-shots/*.png
```

The offline screenshot is taken by hand: sign in through a proxy, then stop it.
As the account changes, set `TEST_RUNNER_OLQ_NEW_WORD` to a word of lesson 10
that is still new (default `tren`) and `TEST_RUNNER_OLQ_FINISH_LESSON` to a
lesson with new words and no next chapter (default `12`). The sentence-mining
screenshots mine `TEST_RUNNER_OLQ_MINE_WORD` (default `rápido`) in lesson
`TEST_RUNNER_OLQ_MINE_LESSON` (default `19`), then answer due cards until a
Fill the gap card comes up.

### Debug launch arguments

Debug builds accept launch arguments (Xcode: Product › Scheme › Edit Scheme ›
Arguments) to sign in and jump to a screen, which is handy for screenshots:

| Argument | Effect |
| --- | --- |
| `-OLQServer http://localhost:8000 -OLQEmail … -OLQPassword …` | sign in when signed out |
| `-OLQReset YES` | forget the server and sign out at launch |
| `-OLQTab home\|library\|vocabulary\|review\|settings` | open a tab |
| `-OLQLesson 1` | open a lesson in the reader (with `-OLQTab library` or `home`) |
| `-OLQWord zorro` | tap that word once the lesson opens |
| `-OLQReveal YES` | show the first review card's meaning |
| `-OLQSheet import` | open the import sheet in the Library |

They are compiled out of release builds.

## Run on your iPhone

### With a free Apple ID (no paid account)

1. Connect the iPhone with a cable and trust the Mac. On the phone, turn on
   Settings › Privacy & Security › Developer Mode (it asks to restart).
2. In Xcode, Settings › Accounts, add your Apple ID.
3. Select the **OpenLingQ** target › Signing & Capabilities, tick *Automatically
   manage signing* and choose your *Personal Team*. Or set `DEVELOPMENT_TEAM`
   in `project.yml` to your team ID and run `xcodegen generate` again, so it
   survives regeneration.
4. If Xcode says the bundle ID is taken, change `PRODUCT_BUNDLE_IDENTIFIER` in
   `project.yml` to something unique, like `com.yourname.openlingq`.
5. Pick your iPhone as the run destination and press Run. The first time, the
   phone asks you to trust the developer: Settings › General › VPN & Device
   Management.

Apps signed with a free team expire after 7 days; run from Xcode again to renew.

### With a paid Apple Developer account (TestFlight)

Set your team, then Product › Archive, and in the Organizer choose *Distribute
App › TestFlight & App Store*. Once processed in App Store Connect, add testers
in TestFlight and they install it from the TestFlight app.

## Server address

The first screen asks for the server. You can type it loosely:

- `localhost:8000`, `192.168.1.20:8000`, `nas.local` or any other local host
  gets `http://`; everything else gets `https://`.
- A trailing slash, `/api/v1` or `/login` is ignored.

The app checks `GET /api/v1/instance` before asking for an email and password.
"Create an account" opens the server's `/register` page, as accounts are made on
the web.

Plain-http servers on your network are allowed (App Transport Security permits
arbitrary loads and local networking), since self-hosters often run without TLS
at home. On a real iPhone, `localhost` is the phone itself: use your server's
LAN address or hostname instead, and allow local network access when asked.

A self-hosted server only answers requests for the host in its `APP_URL`, so use
the same address the web app uses.

## Offline

Every lesson you open, the library, the vocabulary's first pages, the review
cards and the dashboard are cached as JSON in Application Support. Offline, the
app shows them with an "Offline" banner. Saving words, answering cards and
finishing lessons go into a queue on disk, replayed in order when the network
comes back or the app returns to the foreground.
