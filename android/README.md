# OpenLingQ for Android

A native Kotlin + Jetpack Compose client for an OpenLingQ server. It talks to the server's JSON API (`/api/v1`), the same one the iOS app uses.

- Package `com.openlingq.app`, Android 9 (API 28) and up, phones and tablets.
- Reading with tap-to-look-up, word statuses, phrases, lesson audio synced to sentences, YouTube lessons.
- Vocabulary, spaced-repetition review, imports (text, article, YouTube), library management.
- Guided courses: the course picker, the path of units and lessons, the lesson player with every exercise type, unit tests, the unit readings in the reader, and the streak, XP and daily goal (see below).
- Works offline: everything you opened is cached, and changes made offline are queued and replayed in order when the server is reachable again.
- English, French and Spanish, following the system language (or the per-app language in Android settings).

## Requirements

- JDK 17 or newer (21 recommended).
- The Android SDK with `platforms;android-37.2` (or newer) and `build-tools`. The app targets API 36, but the current AndroidX libraries need to be compiled against 37.2.

Point Gradle at the SDK with `ANDROID_HOME` or a `local.properties` file containing `sdk.dir=/path/to/sdk`.

```sh
sdkmanager "platforms;android-37.2" "build-tools;36.0.0" "platform-tools"
```

## Build and test

```sh
./gradlew assembleDebug              # app/build/outputs/apk/debug/app-debug.apk
./gradlew testDebugUnitTest          # JVM tests (tokenizer, JSON payloads, outbox, server addresses, the lesson player)
./gradlew connectedDebugAndroidTest  # on a running emulator or connected device
./gradlew lint
```

The audio streaming test in `connectedDebugAndroidTest` is skipped unless you hand it a server:

```sh
./gradlew connectedDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.server=http://localhost:8000 \
  -Pandroid.testInstrumentationRunnerArguments.email=you@example.com \
  -Pandroid.testInstrumentationRunnerArguments.password=... \
  -Pandroid.testInstrumentationRunnerArguments.audioLesson=7
```

## Run on an emulator

Start the web app (see `../web`), then forward the emulator's port 8000 to your machine so the app can reach it as `localhost`:

```sh
emulator -avd <your-avd> &
adb reverse tcp:8000 tcp:8000
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

On the first screen enter `localhost:8000`. Debug builds also accept the server and credentials as launch extras, handy for scripted runs:

```sh
adb shell am start -n com.openlingq.app/.MainActivity \
  --es server localhost:8000 --es email you@example.com --es password ...
```

## Guided courses

The courses the server imports (`go run . courses:import` in `../web`) are under **Courses** on Home (and the school icon of the Library), the same ones as the web's `/guided`. The app follows `web/api/openapi.yaml` (`/guided…`) and the design in `web/resources/docs/contributing/course-design.mdx`.

- **Answers are checked on the server**, by the same engine as the web, so a course update needs no app update. The player sends what was typed, picked, built or heard, and shows the verdict, the note (accents, spelling, typo, speech; a note the app doesn't know yet shows as none) and the answer as written.
- **Exercises**: choose, translate, build with tiles, match, fill the gap (typed or chosen), listen (pick or type), speak. A first wrong answer comes back once at the end (the retry round), after a restart too, from the attempt's `due_again`; the results list the score, XP, streak, new words and what to look at again. A unit test is open at any time for a unit not complete; a passed test completes the unit. A completed unit's reading opens in the app's reader as an ordinary lesson.
- **Listening** uses Gradium's [Phonon](https://gradium.ai/phonon) on the device for the languages the server offers in `speech.phonon` of `GET /instance` (English out of the box; Spanish, Italian, German and the other CC BY-NC checkpoints only on a non-commercial server that enables them). The model files are never in the APK: the app downloads them once from the addresses the server gives, into its own storage, on an unmetered network only. Other languages, and any language before its model is downloaded, use Android's TextToSpeech; where neither has a voice (Latin, or Russian, Ukrainian and Greek without system voice data), the exercise shows the sentence's meaning and asks for the sentence, as the web does. The listen buttons of the reader's word sheet and of reviews use the same voices, and are hidden for a language nothing can speak: TextToSpeech is asked `isLanguageAvailable` first, so a language is never read with another one's voice.
- **Speaking** records the microphone (16 kHz, nothing written to disk) and transcribes it on the device with Desert Ant's Voz, in the 25 languages it knows; the transcript is checked on the server. The first time, Voz downloads its model (about 400 MB). Where Voz can't run or the server turns it off, the exercise says so; listening and speaking can always be skipped ("Can't listen now", "Can't speak now") and skipped ones don't count.
- **Streak, XP and daily goal** are on Home, on Courses (with the goal picker, 10 to 50 XP) and in Settings > Guided courses > Daily goal.
- **Offline**: the catalogue, paths and stats are cached in Room like the rest of the app. Playing needs the server, since it checks the answers; a lesson finished while the server can't be reached is queued in the outbox, with the time it was finished (`finished_at`), and counts on that day (up to three days back) once the server is back (completion is safe to send twice), as is a new daily goal. An attempt left in the middle carries on where it was, after a process restart too.
- **Accessibility**: every control has a TalkBack label (tiles say "Add" or "Remove", matched words say so, verdicts and mistakes are read as they appear); right and wrong are told by an icon and words, not colour alone; layouts follow the font size; with animations turned off (Settings > Accessibility > Remove animations) the player doesn't animate. A hardware keyboard picks choices with 1 to 6 and checks with Enter.

### Phonon's native library

Phonon's Rust runtime isn't published as a Maven package, so `scripts/phonon.sh` builds `libptts_ffi.so` from Gradium's [xn-ptts](https://github.com/gradium-ai/xn-ptts) into `app/src/main/jniLibs/` (arm64-v8a for phones, x86_64 for the emulator; about 9 MB for arm64-v8a). The library is never committed: `jniLibs/` is git-ignored, and CI builds it.

The versions are pinned in one file, `phonon.properties`: the xn-ptts commit (the one `app/src/main/java/com/openlingq/app/speech/PhononTTS.kt` was copied from, so change both together), the NDK, the Rust toolchain and cargo-ndk. `scripts/phonon.sh` builds with them, `app/build.gradle.kts` takes its `ndkVersion` from there, and CI installs them. To move to another version, change it there only.

**In CI**, `.github/workflows/android.yml` runs on every push to `main` and every pull request that touches `android/`: it installs the pinned NDK and Rust toolchain, builds the library with `scripts/phonon.sh`, then runs `./gradlew assembleDebug testDebugUnitTest`, checks that the APK carries the library for both ABIs, and uploads the APK (`openlingq-debug-apk`) and the library (`libptts_ffi-<commit>`) as artifacts of the run. The NDK, cargo and the built library are cached; the library is rebuilt only when `phonon.properties` or `scripts/phonon.sh` changes.

**Locally**, install the tools at the versions in `phonon.properties`, then run the script from this folder:

```sh
sdkmanager "ndk;30.0.16248370"
brew install rustup                       # or rustup.rs
cargo install cargo-ndk --version 4.1.2 --locked
scripts/phonon.sh
```

The script installs the pinned Rust toolchain and the two Android targets with rustup, finds the NDK at `$ANDROID_NDK_HOME`, or else under the SDK of `$ANDROID_HOME` or `local.properties`, and checks xn-ptts out into `build/xn-ptts` (`PHONON_SRC` sets another place). The first build takes a few minutes. To use the library CI built instead, download the `libptts_ffi-<commit>` artifact of a run and unpack it into `app/src/main/jniLibs/`.

A build without the library works and speaks with TextToSpeech only: the app checks for `libptts_ffi.so` before it loads Phonon, and Gradle only warns when the pinned NDK isn't installed to strip native libraries with.

## Install on a phone

- With a cable: turn on USB debugging in Developer options, then `adb install -r app-debug.apk`.
- Without one: copy the APK to the phone and open it; Android asks you to allow installs from that app (Settings > Apps > Special app access > Install unknown apps).

## Server addresses

- Type just the host (`openlingq.example.com`) or a full URL. Without a scheme the app uses `https`, except for local addresses (`localhost`, any IP address, names without a dot, `.local` names), which use `http`.
- Plain `http` is allowed so a server on your own network works, but use `https` for anything reachable from the internet: the session token travels with every request.
- From the Android emulator, `10.0.2.2` is your computer. `adb reverse` lets you use `localhost` instead, on emulators and USB-connected phones alike.
- A phone on the same Wi-Fi can use your computer's LAN address (`192.168.1.20:8000`), provided the server accepts that host name. The development Docker setup only answers to `localhost`; use `adb reverse` with it.

The token is encrypted with a key held in the Android Keystore and kept in DataStore; it is excluded from backups. Signing out revokes it on the server and clears the offline cache and queue.

## Release builds

Release builds are minified and signed with a key you provide. Create a keystore once:

```sh
keytool -genkeypair -v -keystore openlingq-release.jks -alias openlingq \
  -keyalg RSA -keysize 4096 -validity 10000
```

Copy `keystore.properties.example` to `keystore.properties` (both in this folder), fill it in, and build:

```sh
./gradlew assembleRelease   # or bundleRelease for Google Play
```

`keystore.properties` and `*.jks` are git-ignored. Without `keystore.properties` the release build is produced unsigned.

## Layout

```
app/src/main/java/com/openlingq/app/
  OpenLingQApp.kt     application + dependency container (HTTP client, database, repositories)
  MainActivity.kt
  data/               API models and Retrofit interface, session storage, Room cache and outbox, repositories
  reading/            tokenizer (ICU, mirrors resources/js/lib/tokenize.ts) and lesson text model
  playback/           Media3 playback service and controller for lesson audio
  ondevice/           Desert Ant's Voz and Tongue, the audio decoder and the microphone recorder
  speech/             the voices guided courses listen with: Phonon (PhononTTS.kt, from xn-ptts) and TextToSpeech
  ui/                 Compose screens: signin, home, library, reader, vocabulary, review, settings, guided (courses, path, player)
app/src/test/         JVM tests, with JSON fixtures recorded from a real server
app/src/androidTest/  instrumented tests (tokenizer on device, Compose smoke tests, a whole lesson played, audio streaming)
scripts/phonon.sh     builds Phonon's native library, at the versions in phonon.properties
```
