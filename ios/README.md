# OpenLingQ for iOS

The native iPhone and iPad app: read lessons with tappable, colour-coded words,
look words up, review them with flashcards, learn a language from scratch with
guided courses, and keep working offline. SwiftUI, iOS 18+, Swift 6. Its
dependencies are on-device models. Desert Ant Labs'
[Voz and Tongue](https://github.com/Desert-Ant-Labs/desert-ant-core): Voz
transcribes a recording before it's uploaded, and what a learner says in a
guided course's speaking exercise (the 337 MB model downloads on first use);
Tongue suggests a pasted text's language. Both can be turned off in Settings,
or for every user with the server's `desertant.enabled`. Gradium's
[Phonon](https://github.com/gradium-ai/xn-ptts) reads guided courses and the
reader's words aloud where the server offers a model for the language (see
[Listening](#listening-in-guided-courses)). It talks to any OpenLingQ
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
│   ├── Features/            Onboarding, Home, Library, Reader, Vocabulary, Review, Guided, Settings
│   ├── Support/             tokenizer, theme colours, shared views, speech (Phonon and system voices)
│   └── Resources/           asset catalog and Localizable.xcstrings (en, fr, es)
├── OpenLingQTests/          unit tests (tokenizer, decoding real payloads, offline queue, addresses,
│                            the guided player's answer flow and exercises)
└── OpenLingQUITests/        UI tests (launch smoke test, optional end-to-end sign-in, playing a guided lesson)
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

The end-to-end UI tests sign in through the screens and save a word, and
play a guided course's next lesson to the end (`GuidedTests`, with
`TEST_RUNNER_OLQ_GUIDED_COURSE`, default `es-en`, after `go run .
courses:import` on the server). They are skipped unless you point them at a
server with the seeded account:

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

The guided course screenshots (`test10Guided`, `test11GuidedDark`,
`test12GuidedFrench`, and `testIPadGuided` on the iPad Air 11-inch) play the
next lesson of `TEST_RUNNER_OLQ_GUIDED_COURSE` (default `es-en`), so run them
on an account part way through the course's first unit (the reading shot needs
the unit complete), against a copy of the database you can throw away.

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
| `-OLQGuided courses\|es-en` | open the guided courses, or a course's path, from Home |
| `-OLQGuidedLesson 2` / `-OLQGuidedTest 1` | play that lesson, or that unit's test, once the path opens |
| `-OLQNoVoice YES` | act as if no voice could read the course's language |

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

## Guided courses

Home shows the streak, today's XP against the daily goal and the last seven
days, then the guided course played last with its next lesson. **Browse
courses** opens the catalogue (the study language's courses first), and a
course opens its path: units of lessons that open in order, the unit test
(80% right on the first try completes the unit) and the unit's reading,
which opens in the reader once the unit is complete. The daily goal is set on
the catalogue and in Settings.

A lesson plays full screen: its tip and new words, then its exercises
(choose, translate, build with tiles, match, fill the gap, listen, speak).
Answers are checked on the server, as on the web, so the app never holds the
answers. An exercise missed on the first try comes back once at the end, then
the results show the score, the XP, the streak, the words added and what to
look at again. The attempt in progress is remembered, so a lesson left half
way carries on where it was. With a hardware keyboard, the number keys pick a
choice and Return checks and goes on. VoiceOver reads each verdict, matching
says which pair was wrong, and no state is shown by colour alone.

### Listening in guided courses

Listening exercises, the speaker buttons and a word's listen button in the
reader read aloud on the device, behind one interface (`Support/Speech.swift`):

1. **Phonon**, Gradium's on-device text to speech, for a language the
   server lists in `instance.speech.phonon`. No checkpoint ships in the app
   (English is Apache-2.0, the others CC BY-NC 4.0): each is downloaded the
   first time a course or a reading in that language opens, into Application
   Support, and checked against its manifest. It speaks with the voice the
   server names in `voice.name`. It can be turned off in Settings.
2. **The system's voices** (`AVSpeechSynthesizer`) otherwise, for instance
   for Russian, Ukrainian and Greek, which have no Phonon checkpoint, and while a
   Phonon model downloads.
3. **The meaning**, where neither has a voice: the exercise shows the
   sentence's translation and asks for the sentence.

On iOS, Phonon runs its models through Core ML, so it needs an exported Core
ML bundle (a folder with `bundle.json`, from Phonon's `export_coreml`), not
the raw checkpoint files (`config`, `tokenizer`, `weights_q8`) the API lists
for the CPU runtime. The server offers it as `files.coreml`, a URL ending in
`/` that serves `bundle.json` and every file it lists at the same relative
paths; `speech:download en` fetches the English one. `PhononModels.download`
fetches `bundle.json` each time a language is first used in a run of the app,
keeps the files while its `built` stamp is unchanged, and replaces them whole
when it changes. A bundle holds many voices, sorted by name, so the app
switches to `voice.name` after loading it, and reads with the system's voices
when the bundle doesn't have that voice, when there is no `files.coreml`, and
while the bundle downloads. Offline, a bundle downloaded before still speaks.
`log stream --predicate 'subsystem == "com.openlingq.app"'`
on the simulator (or Console for a device) shows which voice spoke.

Speaking exercises record the learner (the app asks for the microphone
once), transcribe it on the device with Voz and send only the text. Where
Voz can't run, or the server turns the on-device models off, and for a
learner who can't listen or speak now, **Can't listen now** and **Can't
speak now** skip the exercise without counting it.

## Offline

Every lesson you open, the library, the vocabulary's first pages, the review
cards, the dashboard, the guided courses and their paths are cached as JSON in
Application Support. Offline, the app shows them with an "Offline" banner.
Saving words, answering cards, finishing lessons, finishing a guided lesson
and changing the daily goal go into a queue on disk, replayed in order when the
network comes back or the app returns to the foreground. Guided answers are
checked on the server, so a lesson's exercises need the network; one finished
just as the network went away is kept and sent later.
