# Contributing

Contributions are welcome. Verdy targets Apple Silicon Macs running macOS 15 or newer only; do not add Windows, Linux, Intel, or universal build paths.

## Workflow

1. Fork the repository and create a branch off `main`.
2. Install the toolchain and dependencies described in [Requirements](#requirements).
3. Make your change.
4. If you changed exported Go service methods or model structs, regenerate bindings with `wails3 generate bindings -clean=true -time-type=Date` and commit the result. Never edit `frontend/bindings/` by hand.
5. Run the [quality gate](#quality-gate):

   ```bash
   ./scripts/bundle.sh
   ```

6. Test the real macOS app with `./scripts/dev.sh`.
7. Open a pull request against `main`.

## Guidelines

- Keep changes focused; do not combine unrelated refactors with fixes.
- Use pnpm, not npm or yarn; the lockfile is `frontend/pnpm-lock.yaml`.
- Follow `.editorconfig`: tabs, LF endings, final newline.
- Use concise, imperative commit subjects, e.g. `Add model filtering`. Do not use conventional prefixes such as `feat:` or `fix:`.
- Update `README.md` when user-visible behavior changes.
- Include the commands you ran and their results in the pull request description.
- Format Markdown with `./scripts/format-docs.sh`; it skips `CHANGELOG.md`, which flatlog owns.

## Requirements

- Apple Silicon Mac running macOS 15 or newer
- Go 1.26 or newer
- Wails 3 CLI (`wails3`)
- Node.js and pnpm
- Xcode Command Line Tools

Install the Wails CLI:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

## Setup

```bash
cd frontend && pnpm install && cd ..
wails3 generate bindings
```

Use pnpm, not npm or yarn; the lockfile is `frontend/pnpm-lock.yaml`.

## Scripts

```bash
./scripts/dev.sh             # hot-reload dev loop (wails3 dev)
./scripts/dev.sh --release   # bundle, install to /Applications, and launch
./scripts/bundle.sh          # quality gate + release artifacts
```

`./scripts/bundle.sh` writes these to `dist/`:

| Artifact                | Contents                       |
| ----------------------- | ------------------------------ |
| `Verdy.app`             | Ad-hoc signed arm64 app bundle |
| `Verdy-macos-arm64.zip` | Zipped app bundle              |
| `SHA256SUMS`            | SHA-256 digests                |

## Commands

| Task                | Command                                                |
| ------------------- | ------------------------------------------------------ |
| Run                 | `wails3 dev`                                           |
| Package             | `wails3 task package`                                  |
| Frontend build      | `cd frontend && pnpm run build`                        |
| Go tests            | `go test ./...`                                        |
| Go vet              | `go vet ./...`                                         |
| Go format           | `go fmt ./...`                                         |
| Regenerate bindings | `wails3 generate bindings -clean=true -time-type=Date` |

## Architecture

- `main.go` creates the Wails application and window, and embeds `frontend/dist`.
- `service.go` exposes the bound service: `GetSettings`, `SaveSettings`, `ListModels`, `TestConnection`, `Generate`, and `SaveOutput`.
- `open_file.go` shows the native open panel and loads UTF-8 text files for the input pane.
- `save_output.go` shows the native save panel and writes the generated output as plain text.
- `api.go` performs HTTP calls to `{endpoint}/chat/completions` and `{endpoint}/models`.
- `prompts.go` builds the proofread/email prompts and tone instructions.
- `settings.go` owns settings persistence and permissions.
- `frontend/` is the Svelte 5 UI. It reaches Go only through `frontend/bindings/`; there is no local HTTP server and no `fetch` to an API.

Generated bindings must not be edited by hand. After changing exported Go service methods or model structs, regenerate them and commit the result.

## Project layout

| Path                      | Purpose                                               |
| ------------------------- | ----------------------------------------------------- |
| `frontend/src/`           | Svelte 5 frontend                                     |
| `frontend/bindings/`      | Generated JS bindings (do not edit)                   |
| `main.go`                 | Wails entrypoint and window setup                     |
| `service.go`              | Bound service methods                                 |
| `open_file.go`            | Open panel and text file loading                      |
| `api.go`                  | HTTP client, endpoint handling, response metadata     |
| `prompts.go`              | Prompts and tone instructions                         |
| `settings.go`             | Settings persistence                                  |
| `scripts/`                | Development and release scripts                       |
| `build/`                  | Wails app metadata and macOS packaging assets         |
| `assets/icon.png`         | Icon for docs (1024×1024 copy of `build/appicon.png`) |
| `build/appicon.png`       | App icon source (1024×1024)                           |
| `build/darwin/icons.icns` | App icon, generated from `build/appicon.png`          |

To change the icon, replace `build/appicon.png` and `assets/icon.png`, then regenerate `icons.icns`:

```bash
cd build && wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename /tmp/verdy-icon.ico && cd ..
```

## Quality gate

Run from the repository root; every command must exit `0`:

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

`./scripts/bundle.sh` runs the equivalent gate with check-only formatting and bindings-change detection, then builds the release artifacts.

## CI

`.github/workflows/ci.yml` runs on pushes to `main` and on pull requests. It builds the frontend, checks that the Wails bindings are committed, then runs `gofmt`, `go vet` for darwin/arm64, and `go test` on Linux. `-tags purego` with `CGO_ENABLED=0` lets Wails compile there without cgo. The signed macOS build runs only in the release workflow.

## Releases

Releases are built by `.github/workflows/release.yml` when a `v*` tag is pushed. The tag must match `info.version` in `build/config.yml`:

```bash
# Set info.version in build/config.yml, commit, push main, then tag.
git push origin main
git tag v0.1.1
git push origin v0.1.1
```

The workflow runs `./scripts/bundle.sh` on a macOS arm64 runner and attaches `Verdy-macos-arm64.zip` and `SHA256SUMS` to the GitHub release. The Homebrew cask that consumes that zip is maintained in a separate repository.

## Reporting issues

Include the macOS version, the endpoint type (OpenAI or local server), and reproduction steps. Never paste API keys.
