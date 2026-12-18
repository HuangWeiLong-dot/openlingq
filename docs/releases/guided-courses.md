# Guided courses

OpenLingQ now teaches complete beginners, not only readers. A guided course is a path of five-minute lessons from your first words up to about A2, on the web, on iPhone and iPad, and on Android, with the same progress everywhere. Every word a lesson teaches joins your vocabulary and your reviews, and each unit ends with a short reading that opens in the reader.

## What is new

- **Seven courses**, all taught from English: Spanish, Italian, German, Russian, Ukrainian, Greek and Latin. Latin is also new as a study language, so the reader, the vocabulary and the reviews work in Latin too (macrons don't count when words are saved, and Latin words link to Logeion).
- **Seven kinds of exercise**: choose the translation, write it, build the sentence from tiles, match the pairs, fill in the gap, listen, and say the sentence. A missed exercise comes back once at the end of the lesson, also after a reload or a restart of the app.
- **A unit test** to skip a unit you already know: 80% right on the first try completes it.
- **Answers are checked on the server**, the same way on every platform, with several right answers per exercise and notes for small slips: accents, spelling (such as a Greek σ for a final ς) and typos. Russian and Ukrainian stress marks, the Greek tonos and Latin macrons are never needed; numbers may be typed in figures.
- **XP, a daily goal and a streak**, counted for lessons, unit tests, flashcard reviews and finished readings, with streak freezes for a missed day. Days follow your time zone, and a lesson finished offline in the apps counts on the day it was finished.
- **Speech on the device.** Listening exercises and every listen button speak with Gradium's Phonon voices where the server offers one, else with the device's own voices. Speaking exercises are transcribed on the device with Desert Ant Labs' Voz, so recordings never leave it.
- **Accessible play**: keyboard only on the web (number keys pick, Enter checks), screen reader labels, right and wrong told by words and icons as well as colour, and reduced motion respected.
- The interface of the courses is in English, French and Spanish on every platform.

## What the operator needs to do

- **Import the courses.** Docker Compose does it on start. With the single binary, run `./openlingq courses:import` after `migrate`, and again after each upgrade: it only changes what changed and keeps everyone's progress. See [Upgrading](../../web/resources/docs/self-hosting/upgrading.mdx).
- **Voices (Phonon).** English (`gradium/phonon-31m-en`, Apache-2.0) is on out of the box and loads from Hugging Face; run `speech:download en` to serve it from your own server, which also fetches the Core ML bundle the iOS app needs.
- **Gated voices.** Spanish, Italian, German (and French and Portuguese for the reader) use the 40m and multilingual checkpoints, which are **CC BY-NC 4.0: non-commercial use only**. A server that charges for access must not offer them. On a free server: accept their terms on Hugging Face, run `HF_TOKEN=... ./openlingq speech:download es it de`, then set `PHONON_LANGUAGES=en,es,it,de` and `PHONON_NONCOMMERCIAL=true`. iOS speaks them only from a Core ML bundle you export yourself; none is published, and an export carries the same licence. See [Speech](../../web/resources/docs/self-hosting/configuration.mdx#speech).
- **No Phonon voice exists for Russian, Ukrainian, Greek or Latin.** The first three use the device's voices; Latin has none on purpose (no device voice reads the classical pronunciation the course teaches), so its listening exercises show the meaning instead, and it has no speaking exercises.
- **Android's Phonon library.** `libptts_ffi.so` (about 9 MB for arm64) is not in git: `android/scripts/phonon.sh` builds it from xn-ptts with cargo-ndk and the NDK. Decide whether to commit it or build it in CI before publishing an APK. An APK built without it works, and speaks with Android's TextToSpeech only.

## Known limitations

- The course content was written and reviewed carefully, but not yet by native teachers. A few points are marked for a native speaker to confirm, for example Russian stress on one-syllable words, Ukrainian *за́вжди*, the Greek final ν, and some accepted Spanish, German and Italian answers.
- Playing a lesson needs the server, since it checks the answers. The apps cache the catalogue, the path and the stats, and queue a finished lesson until the server is back; it counts on the day it was finished for up to three days.
- Without a voice for a language on the device (Russian, Ukrainian or Greek on some devices, Latin everywhere), listening exercises show the meaning and ask for the sentence.
- Speaking needs Voz, a download of about 400 MB the first time, in a browser that can run it; it can always be skipped.
- Courses are taught from English only, though the interface around them is in English, French and Spanish.
- Course format: words with several roles share one gloss (Spanish *la*, Russian *все*); a hyphenated word (*по-ру́сски*) is two tiles in a build exercise; English contractions expand one fixed way; tips are not checked against the glossary; people's names need every case form listed.
