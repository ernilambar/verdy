# AGENTS.md

## Overview

Verdy is a macOS desktop app for proofreading and rewriting text through any OpenAI-compatible API. The UI is Svelte 5 + Vite running inside a Wails 3 WebView; the backend is Go, and the product ships as a native `.app` via a Homebrew cask. Apple Silicon and macOS 15+ only.

## Setup

Requires macOS 15+ on Apple Silicon, Go 1.26+, Node.js 24+, pnpm (pinned to `pnpm@12.18.0` by `frontend/package.json`), the Wails 3 CLI, and Xcode Command Line Tools.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
cd frontend && pnpm install && cd ..
wails3 generate bindings
```

Runtime configuration is entered in the app's Settings screen and stored at `~/Library/Application Support/net.nilambar.verdy/settings.json`. There are no environment variables or `.env` files.

## Commands

| Command                                                | Purpose                                                                                              |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- |
| `./scripts/dev.sh`                                     | Run the hot-reload dev loop via `wails3 dev`                                                         |
| `./scripts/dev.sh --release`                           | Bundle, install to `/Applications`, and launch                                                       |
| `wails3 dev`                                           | Run the native app with hot reload (Go + Vite) directly                                              |
| `wails3 task package`                                  | Build and bundle the macOS `.app`                                                                    |
| `cd frontend && pnpm run build`                        | Build the frontend only                                                                              |
| `go test ./...`                                        | Run tests                                                                                            |
| `go vet ./...`                                         | Run static checks (no linter is configured)                                                          |
| `go fmt ./...`                                         | Format Go sources                                                                                    |
| `./scripts/format-docs.sh`                             | Format all Markdown, including `CHANGELOG.md`, with Prettier `3.10.3` (needs network on first run)   |
| `./scripts/format-docs.sh --check`                     | Check Markdown formatting without writing                                                            |
| `wails3 generate bindings -clean=true -time-type=Date` | Regenerate bindings after changing exported Go service methods or types                              |
| `npx --yes @nilambar/flatlog@3.4.0 validate`           | Validate the changelog                                                                               |
| `./scripts/bundle.sh`                                  | Run the quality gate and write `dist/Verdy.app`, `dist/Verdy-macos-arm64.zip`, and `dist/SHA256SUMS` |

## Conventions

- **Two-process boundary.** Go owns all filesystem, network, and settings access. The frontend talks to the backend only through generated bindings in `frontend/bindings/`; never use `fetch` or an HTTP client from `frontend/src`. There is no local HTTP server. Never hand-edit generated bindings.
- **Settings have one owner.** `frontend/src/lib/settings.js` is the only persistence entry point. `settings.go` owns the JSON file, the blank-API-key merge behavior, and `0700`/`0600` permissions. API keys stay in the Go process.
- **OpenAI-compatible contract.** Requests go to `{endpoint}/chat/completions` and `{endpoint}/models`; responses must expose `choices[].message.content`, `usage`, and `model`. Endpoint normalization (trailing slash, already-suffixed path) lives in `api.go`.
- **Platform scope.** Keep builds and code paths to macOS 15+ on arm64. Do not add Windows, Linux, Intel, or universal targets.
- **CI runs on Linux.** `.github/workflows/ci.yml` builds the frontend, checks that the bindings are committed, then runs `gofmt`, vet and tests on `ubuntu-latest` with `CGO_ENABLED=0 -tags purego`, which lets Wails compile without cgo; this is not a Linux target. Only `.github/workflows/release.yml` uses a macOS runner, which costs 10× in this private repo. Keep it that way.
- **Changelog.** `CHANGELOG.md` is managed with [flatlog](https://github.com/ernilambar/flatlog), never hand-formatted. Add entries with `npx --yes @nilambar/flatlog@3.4.0 bullet "Fixed: ..."`, promote releases with `npx --yes @nilambar/flatlog@3.4.0 release <version>`, and start the next cycle with `npx --yes @nilambar/flatlog@3.4.0 next`. Validate with `npx --yes @nilambar/flatlog@3.4.0 validate` before committing; a changelog that fails validation must not be committed.
- **Style and packages.** Follow `.editorconfig` for formatting. Use pnpm only; the lockfile is `frontend/pnpm-lock.yaml`, and `npm`/`yarn` are not supported.

## Architecture

- `main.go` creates the Wails application and window, and embeds `frontend/dist`.
- `service.go` exposes the bound service: `GetSettings`, `SaveSettings`, `ListModels`, `TestConnection`, `Generate`, and `SaveOutput`.
- `open_file.go` shows the native open panel and loads UTF-8 text files for the input pane; `save_output.go` shows the native save panel and writes the generated output as plain text.
- `api.go` performs HTTP calls, endpoint handling, and response metadata; `prompts.go` builds the proofread/email prompts and tone instructions; `settings.go` owns settings persistence and permissions.
- `frontend/src/` is the Svelte 5 UI; `frontend/bindings/` is generated; `scripts/` holds development and release scripts; `build/` holds Wails app metadata and macOS packaging assets.

## Gotchas

- `frontend/bindings/` is generated from the Go service methods and is committed. After changing exported Go service methods or model structs, run `wails3 generate bindings -clean=true -time-type=Date` and commit the result; CI fails if the bindings are stale.
- `frontend/dist/` is embedded in `main.go` and ignored by git; build the frontend before compiling, vetting, or testing Go.
- `build/darwin/icons.icns` is generated from `build/appicon.png`. To change the icon, replace `build/appicon.png` and `assets/icon.png` (a 1024×1024 copy of it), then run `cd build && wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename /tmp/verdy-icon.ico && cd ..`.
- `wails3` and Xcode Command Line Tools are required; `scripts/bundle.sh` and `scripts/dev.sh` refuse to run off macOS or Apple Silicon.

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

`wails3 task package` is the end-to-end check: it runs `go mod tidy`, regenerates bindings, builds the frontend and Go binary, and ad-hoc signs `bin/verdy.app` as an Apple Silicon app. `./scripts/bundle.sh` runs the equivalent gate with check-only formatting and bindings-change detection, then writes the release artifacts to `dist/`. A change is not complete until this passes.
