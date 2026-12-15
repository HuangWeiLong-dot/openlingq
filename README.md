# openlingq

[![Discord](https://img.shields.io/discord/1582105755967037635?label=Discord&logo=discord&logoColor=white&color=5865F2&style=for-the-badge)](https://discord.gg/G7SZgjTDQr)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue?style=for-the-badge)](LICENSE)

An open source alternative to LingQ.

Read and listen to things you like in the language you're learning. Click the words you don't know. The app remembers them.

Almost everything on the roadmap below works today: you can self-host it now with a single binary or a Docker image. Only the hosted version is still on the way. The [docs](web/resources/docs/index.mdx) cover getting started and self-hosting. Come say hi on [Discord](https://discord.gg/G7SZgjTDQr).

## Roadmap

### Reading
- [x] Import text, EPUB (whole books), and web articles
- [x] Click a word to look it up, mark it as known, learning, or ignored
- [x] Track words by lemma, so *went* counts as *go*
- [x] Phrases and multi-word expressions
- [x] Proper word splitting for Japanese, Chinese, Korean, Thai

### Listening
- [x] Import YouTube videos with subtitles
- [x] Import audio and podcasts, transcribe them
- [x] Audio synced sentence by sentence, with loop and replay

### Review
- [x] Built-in spaced repetition
- [x] Anki export

### Your data
- [x] Export everything (words, lessons, progress) as CSV or JSON
- [x] Self-host with a single binary or Docker image
- [ ] Hosted version for people who don't want to self-host

### Integrations
- [x] MCP server, so Claude and other AI assistants can read your known words and turn any text into a lesson at your level

### Everywhere
- [x] Works well on phones and tablets
- [x] Sync across devices
- [x] Offline reading
- [ ] Native iOS and Android apps (in progress, in [`ios/`](ios) and [`android/`](android))

## Repository

- [`web/`](web): the server and the web app. [Laravel for Go](https://go.laravel.com), PostgreSQL, [Inertia](https://inertiajs.com) + React + TypeScript, Tailwind CSS, Vite+. It also serves the JSON API the apps use ([`web/api/openapi.yaml`](web/api/openapi.yaml)).
- [`ios/`](ios): the iPhone and iPad app. SwiftUI.
- [`android/`](android): the Android app. Kotlin and Jetpack Compose.
- [`discord/`](discord): Captain Haddock, the community Discord bot. Go.

## Contributing

Code, design, translations and bug reports are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md), and say hi on [Discord](https://discord.gg/G7SZgjTDQr) before anything big.

## License

[AGPL-3.0](LICENSE)
