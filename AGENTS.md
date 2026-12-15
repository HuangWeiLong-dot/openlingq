# OpenLingQ

A monorepo with three apps that share one server, plus the community Discord bot.

- `web/` — the server and web app (Laravel for Go, Inertia, React). It also serves the JSON API at `/api/v1` that the native apps use. Read `web/AGENTS.md` before working there, and run its commands from `web/`.
- `ios/` — the iPhone and iPad app (SwiftUI, SwiftData). Read `ios/README.md`.
- `android/` — the Android app (Kotlin, Jetpack Compose, Room). Read `android/README.md`.
- `discord/` — Captain Haddock, the community Discord bot (Go, discordgo). Read `discord/README.md`.

The API contract is `web/api/openapi.yaml`. Change it together with the server handlers and both apps.
