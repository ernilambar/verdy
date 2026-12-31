# Contributing

See [AGENTS.md](AGENTS.md) for setup, commands, architecture, conventions and the quality gate.

Contributions are welcome. Verdy targets Apple Silicon Macs running macOS 15 or newer only; do not add Windows, Linux, Intel, or universal build paths.

## Workflow

1. Fork the repository and create a branch off `main`.
2. Set up the toolchain as described in [AGENTS.md](AGENTS.md#setup).
3. Make your change.
4. If you changed exported Go service methods or model structs, regenerate bindings with `wails3 generate bindings -clean=true -time-type=Date` and commit the result. Never edit `frontend/bindings/` by hand.
5. Run the [quality gate](AGENTS.md#quality-gate):

   ```bash
   ./scripts/bundle.sh
   ```

6. Test the real macOS app with `./scripts/dev.sh`.
7. Open a pull request against `main`.

## Guidelines

- Keep changes focused; do not combine unrelated refactors with fixes.
- Use concise, imperative commit subjects, e.g. `Add model filtering`. Do not use conventional prefixes such as `feat:` or `fix:`.
- Update `README.md` when user-visible behavior changes.
- Include the commands you ran and their results in the pull request description.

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

Report bugs through [GitHub issues](https://github.com/ernilambar/verdy/issues). Include the macOS version, the endpoint type (OpenAI or local server), and reproduction steps. Never paste API keys.
