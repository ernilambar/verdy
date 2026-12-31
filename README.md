<img src="assets/icon.png" alt="Verdy icon" width="128">

# Verdy

A simple Mac app that fixes your grammar fast and makes your writing better.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/verdy?label=release&color=blue)](https://github.com/ernilambar/verdy/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/verdy/ci.yml?branch=main&label=CI)](https://github.com/ernilambar/verdy/actions/workflows/ci.yml)
[![Supported platforms](https://img.shields.io/badge/platform-macOS%2015%2B-blue?logo=apple)](#install)
[![License](https://img.shields.io/github/license/ernilambar/verdy?label=license&color=blue)](LICENSE)

Proofread and rewrite text through any OpenAI-compatible API. Svelte 5 + Vite frontend, Go (Wails 3) backend, packaged as a native macOS `.app`. Apple Silicon and macOS 15+ only.

## Install

Install with [Homebrew](https://brew.sh):

```bash
brew install --cask ernilambar/tap/verdy
```

Upgrade later with `brew upgrade --cask verdy`. Or [build it from source](CONTRIBUTING.md#requirements):

```bash
git clone https://github.com/ernilambar/verdy.git
cd verdy
./scripts/dev.sh --release
```

That runs the quality gate, builds `dist/Verdy.app`, installs it to **Applications**, and launches it. Release builds are ad-hoc signed, not notarized. If macOS blocks the first launch, right-click Verdy in Finder, choose **Open**, and confirm.

## Configure

On first launch, open **Settings** and fill in:

| Field        | Description                                                                                                                 |
| ------------ | --------------------------------------------------------------------------------------------------------------------------- |
| Endpoint URL | OpenAI-compatible API base URL, e.g. `https://api.openai.com/v1`. `/chat/completions` is appended automatically.            |
| API Key      | Optional. Bearer token sent with each request when set. Leave blank to use the stored key, or when the server needs no key. |
| Model        | Model ID, e.g. `gpt-4o-mini` or `llama3.1`. **Load** fetches model IDs from the endpoint when supported.                    |

**Test connection** checks the endpoint and model, sending the API key when one is set. **Save** persists the form.

### Writing

| Field               | Default    | Description                                                                                                                                                 |
| ------------------- | ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Custom instructions | empty      | Up to 2,000 characters, applied in every mode: language, spelling, slang policy, house style. They override style and wording, but never the output format. |
| Email greeting      | `Hi,`      | Exact first line of every generated email. Leave blank to let the model choose one.                                                                         |
| Email sign-off      | `Regards,` | Exact closing lines of every generated email, verbatim. Put your name on the next line if you want one. Leave blank to let the model choose.                |

Greeting and sign-off apply only to Email mode. A blank field means no greeting or sign-off rule is sent.

Settings are stored at:

```text
~/Library/Application Support/net.nilambar.verdy/settings.json
```

The directory is created with `0700` permissions and the file with `0600`.

## Use

1. Paste or type text, or choose **File > Open…** (⌘O) to load a `.txt`, `.text`, or Markdown file; 2–20,000 characters are accepted.
2. Pick a mode: **Proofread** or **Email**.
3. Pick a tone: match original, professional, friendly, formal, concise, empathetic, authoritative, commanding, assertive, or neutral.
4. Choose **Generate**, then copy the result, or save it as plain text with **File > Save Output…** (⌘S).

Requests are sent by the Go backend; no API calls are made from the WebView.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
