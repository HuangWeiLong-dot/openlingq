# Contributing to OpenLingQ

Thanks for helping. Code, design, translations, docs and bug reports are all welcome.

Before you start on something big, say hi on [Discord](https://discord.gg/G7SZgjTDQr) or open an issue, so nobody builds the same thing twice and we can agree on the shape first. Small fixes can go straight to a pull request.

## Where things are

| Folder | What it is | How to set it up |
| --- | --- | --- |
| [`web/`](web) | The server and web app: Laravel for Go, PostgreSQL, Inertia + React + TypeScript. It also serves the JSON API the apps use. | [Contributing docs](web/resources/docs/contributing/index.mdx) |
| [`ios/`](ios) | The iPhone and iPad app (SwiftUI). | [`ios/README.md`](ios/README.md) |
| [`android/`](android) | The Android app (Kotlin, Jetpack Compose). | [`android/README.md`](android/README.md) |
| [`discord/`](discord) | Captain Haddock, the community Discord bot (Go). | [`discord/README.md`](discord/README.md) |

The full web guide is also served by any instance at `/docs/contributing`. It covers local setup, the tests, project layout, conventions, translations and how the docs work.

## Quick start (web)

You need Go 1.27, Node.js (`^22.18.0`, `^24.11.0` or 26+) and PostgreSQL.

```bash
git clone https://github.com/alexisbcz/openlingq.git
cd openlingq/web
npm install
cp .env.example .env
go run . key:generate
go run . migrate
go run . db:seed      # test@example.com / password, studying Spanish
go run . courses:import  # the guided courses
npm run dev           # http://localhost:8000
```

## New features on every platform

OpenLingQ should feel like the same app on the web, iPhone and Android. If you add a feature people can see or use, such as a new screen, a new action or a new setting, please build it for all three: `web/`, `ios/` and `android/`. They can come in one pull request or in a few linked ones.

If you can't, because you only know one platform or have no way to test the others, that's fine. Say so in the pull request and list what is missing. A team member will then make sure the feature reaches the other platforms, either by porting it or by opening an issue to track it. Fixes and visual tweaks that only concern one platform don't need this.

## Before you open a pull request

Run the checks for the part you changed:

| Part | Checks |
| --- | --- |
| `web/` | `go vet ./...`, `gofmt -w .`, `npm run types:check`, `npm run check`, `npm run build`, `go test ./...` |
| `ios/` | `xcodebuild test` (see `ios/README.md`) |
| `android/` | `./gradlew testDebugUnitTest lint` |
| `discord/` | `go vet ./...`, `gofmt -w .` |

Also:

- **Add or update tests** for the behavior you change. On the web, that means HTTP feature tests in `web/tests/feature`.
- **Change the API in one go.** `web/api/openapi.yaml` is the contract between the server and the apps. A change to it goes with the server handlers and both apps, in the same pull request where possible.
- **Translate every message.** The interface is in English, French and Spanish, and English is the source. Web dictionaries are in `web/resources/js/lib/i18n/dictionaries/` (a missing key fails `npm run types:check`), server messages in `web/i18n/messages.go`, iOS strings in `Localizable.xcstrings`, and Android strings in `res/values*/strings.xml`. If you can't write a language, say so in the pull request and someone will help.
- **Match the code around you.** [`AGENTS.md`](AGENTS.md) and [`web/AGENTS.md`](web/AGENTS.md) hold the conventions. They are written for coding agents but apply to everyone.
- **Show UI changes.** Add screenshots of what changed, on desktop and phone, in light and dark mode when it matters.

## Commits and pull requests

Commit subjects follow [Conventional Commits](https://www.conventionalcommits.org): `type(scope): summary`, in lower case and the imperative. For example `fix(ios): keep vocabulary search visible` or `feat(web): add watercolor illustrations`. Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`. Scopes are usually `web`, `ios`, `android`, `api`, `docs` or a feature area.

Keep each pull request to one change, and say in its description what it does and why. Link the issue it closes, if any.

## Illustrations

The watercolor illustrations on the site are painted from short programs in `web/resources/illustrations/`. See its README, and the `watercolor-illustrations` skill in `web/.agents/skills/`, to repaint one or add a new one.

## Coding agents

Using Claude Code, Codex or another agent is fine. The repository is set up for them: `AGENTS.md` files describe each part, and `web/.agents/skills/` has one skill per area. You are still responsible for what you submit: read the diff and run the checks before asking for review.

## License

OpenLingQ is under the [AGPL-3.0](LICENSE). By contributing, you agree that your contributions are licensed under it too.
