# OpenLingQ for Android

A native Kotlin + Jetpack Compose client for an OpenLingQ server. It talks to the server's JSON API (`/api/v1`), the same one the iOS app uses.

- Package `com.openlingq.app`, Android 9 (API 28) and up, phones and tablets.
- Reading with tap-to-look-up, word statuses, phrases, lesson audio synced to sentences, YouTube lessons.
- Vocabulary, spaced-repetition review, imports (text, article, YouTube), library management.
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
./gradlew testDebugUnitTest          # JVM tests (tokenizer, JSON payloads, outbox, server addresses)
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
  ui/                 Compose screens: signin, home, library, reader, vocabulary, review, settings
app/src/test/         JVM tests, with JSON fixtures recorded from a real server
app/src/androidTest/  instrumented tests (tokenizer on device, Compose smoke tests, audio streaming)
```
