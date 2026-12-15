# openlingq

[![Discord](https://img.shields.io/discord/1582105755967037635?label=Discord&logo=discord&logoColor=white&color=5865F2&style=for-the-badge)](https://discord.gg/G7SZgjTDQr)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue?style=for-the-badge)](LICENSE)

An open source alternative to LingQ.

Read and listen to things you like in the language you're learning. Click the words you don't know. The app remembers them.

Early days. Nothing works yet. Come say hi on [Discord](https://discord.gg/G7SZgjTDQr).

## Roadmap

### Reading
- [ ] Import text, EPUB (whole books), and web articles
- [ ] Click a word to look it up, mark it as known, learning, or ignored
- [ ] Track words by lemma, so *went* counts as *go*
- [ ] Phrases and multi-word expressions
- [ ] Proper word splitting for Japanese, Chinese, Korean, Thai

### Listening
- [ ] Import YouTube videos with subtitles
- [ ] Import audio and podcasts, transcribe them
- [ ] Audio synced sentence by sentence, with loop and replay

### Review
- [ ] Built-in spaced repetition
- [ ] Anki export

### Your data
- [ ] Export everything (words, lessons, progress) as CSV or JSON
- [ ] Self-host with a single binary or Docker image
- [ ] Hosted version for people who don't want to self-host

### Integrations
- [ ] MCP server, so Claude and other AI assistants can read your known words and turn any text into a lesson at your level

### Everywhere
- [ ] Works well on phones and tablets
- [ ] Sync across devices
- [ ] Offline reading

## Tech stack

- [Laravel for Go](https://go.laravel.com) (Go)
- PostgreSQL
- [Inertia](https://inertiajs.com) + React + TypeScript
- Tailwind CSS
- Vite+

## License

[AGPL-3.0](LICENSE)
