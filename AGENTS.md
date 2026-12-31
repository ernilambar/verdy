# AGENTS.md

## Overview

Verdy is a macOS desktop app for proofreading and rewriting text through any OpenAI-compatible API. The UI is Svelte 5 + Vite running inside a Wails 3 WebView; the backend is Go, and the product ships as a native `.app` via a Homebrew cask. Apple Silicon and macOS 15+ only.

## Setup

Requirements: macOS 15+ on Apple Silicon, Go 1.26+, Node.js, pnpm, the Wails 3 CLI, and Xcode Command Line Tools.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
cd frontend && pnpm install && cd ..
wails3 generate bindings
```

Runtime configuration is entered in the app's Settings screen and stored at `~/Library/Application Support/net.nilambar.verdy/settings.json`. There are no environment variables or `.env` files.

## Commands

```bash
# Run the native app with hot reload (Go + Vite)
wails3 dev

# Build and bundle the macOS .app
wails3 task package

# Build the frontend only
cd frontend && pnpm run build

# Tests
go test ./...

# Static analysis (no linter is configured)
go vet ./...

# Format Go sources
go fmt ./...

# Format Markdown docs; CHANGELOG.md is excluded
./scripts/format-docs.sh

# Check Markdown formatting without writing
./scripts/format-docs.sh --check

# Validate the changelog
npx @nilambar/flatlog@3.3.0 validate

# Regenerate bindings after changing exported Go service methods or types
wails3 generate bindings -clean=true -time-type=Date

# Hot-reload development loop
./scripts/dev.sh

# Quality gate + release artifacts in dist/
./scripts/bundle.sh
```

## Conventions

- **Two-process boundary.** Go owns all filesystem, network, and settings access. The frontend talks to the backend only through generated bindings in `frontend/bindings/`; never use `fetch` or an HTTP client from `frontend/src`. Never hand-edit generated bindings.
- **Settings have one owner.** `frontend/src/lib/settings.js` is the only persistence entry point. `settings.go` owns the JSON file, the blank-API-key merge behavior, and `0700`/`0600` permissions. API keys stay in the Go process.
- **OpenAI-compatible contract.** Requests go to `{endpoint}/chat/completions`; responses must expose `choices[].message.content`, `usage`, and `model`. Endpoint normalization (trailing slash, already-suffixed path) lives in `api.go`.
- **Platform scope.** Keep builds and code paths to macOS 15+ on arm64. Do not add Windows, Linux, Intel, or universal targets.
- **CI runs on Linux.** `.github/workflows/ci.yml` lints and tests on `ubuntu-latest` with `CGO_ENABLED=0 -tags purego`, which lets Wails compile without cgo; this is not a Linux target. Only `release.yml` uses a macOS runner, which costs 10× in this private repo. Keep it that way.
- **Changelog.** `CHANGELOG.md` is managed with [flatlog](https://github.com/ernilambar/flatlog), never hand-formatted. Add entries with `npx @nilambar/flatlog@3.3.0 bullet "Fixed: ..."`, promote releases with `npx @nilambar/flatlog@3.3.0 release <version>`, and start the next cycle with `npx @nilambar/flatlog@3.3.0 next`. Validate with `npx @nilambar/flatlog@3.3.0 validate` before committing; a changelog that fails validation must not be committed.
- **Style.** Follow `.editorconfig`: tabs, LF endings, final newline. Use pnpm only; the lockfile is `frontend/pnpm-lock.yaml`, and `npm`/`yarn` are not supported.
- **Markdown.** `./scripts/format-docs.sh` formats `README.md`, `CONTRIBUTING.md`, and `AGENTS.md` with pinned Prettier (`npx --yes prettier@3.10.3`), so the first run needs network. `CHANGELOG.md` is listed in `.prettierignore` because flatlog owns its spacing; never run Prettier on it.

## Quality gate

Run this sequence from the repository root after every change, and confirm each command exits `0` before declaring the task complete:

```bash
cd frontend && pnpm install --frozen-lockfile && cd ..
wails3 generate bindings -clean=true -time-type=Date
cd frontend && pnpm run build && cd ..
go fmt ./...
./scripts/format-docs.sh --check
go vet ./...
go test ./...
wails3 task package
```

`wails3 task package` is the end-to-end check: it runs `go mod tidy`, regenerates bindings, builds the frontend and Go binary, and ad-hoc signs `bin/verdy.app` as an Apple Silicon app. `./scripts/bundle.sh` runs this gate and then writes the release artifacts to `dist/`. A change is not complete until this passes.
