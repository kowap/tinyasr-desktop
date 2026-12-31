<div align="center">

**English**  ·  [Українська](README.uk.md)

# TinyASR Desktop

**Offline dictation for macOS and Linux**<br>
Hold a key and speak. Release it to insert the text at your cursor.

<p align="center">
  <a href="https://github.com/kowap/tinyasr-desktop/releases/latest"><img src="docs/images/download-tinyasr.webp" width="248" alt="Download TinyASR Desktop from the latest GitHub release"></a><br>
  <sub>No package for your platform yet? <a href="#build-from-source">Build from source</a>.</sub>
</p>

<p align="center">
<a href="docs/tinyasr-demo.mp4?raw=true">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/dictation-dark.jpg">
  <img src="docs/images/dictation-light.jpg" width="100%" alt="TinyASR on macOS showing the last phrase and a live draft above a message field. Open the MP4 demo">
</picture>
</a>
</p>

**[▶ Watch demo · 24 s · MP4](docs/tinyasr-demo.mp4?raw=true)**   ·   [macOS](#macos)   ·   [Linux](#linux)   ·   [Dictation modes](#dictation-modes)   ·   [Model](#the-tinyasr-model)   ·   [CLI](#cli)

</div>

**Speech recognition runs entirely on your device.** Dictation and local file transcription make no external network requests. TinyASR Desktop works offline with installed languages and requires no account.

English and Ukrainian are ready to use. The [catalog](#speech-languages) lists **94 language, region and script options**.

## Your first dictation

1. Open TinyASR from the menu bar or system tray. Click the globe and select the language you’ll speak.
2. Click in a text field. Hold **right <kbd>⌘</kbd>** on Mac or <kbd>Super</kbd> + <kbd>Alt</kbd> + <kbd>Space</kbd> on Linux.
3. Say “I’ll be there in ten minutes” and release the shortcut. You’ll see `I’ll be there in ten minutes.` in the field.

Missed the text field? Open the TinyASR panel and click the copy button next to your last phrase.

## Dictation modes

Click the gear to open **Settings**. Choose **Live preview** to follow along with the [demo](docs/tinyasr-demo.mp4?raw=true).

| Mode | While you speak | When you stop |
| --- | --- | --- |
| **After recording** · default | The widget shows a waveform. | The whole phrase appears at the cursor. |
| **Live preview** | A draft appears near the cursor on Mac or at the bottom of the screen on Linux. | TinyASR inserts the finished text. |
| **Type as you speak** | Words appear directly in the field and change as you speak. | TinyASR makes the final corrections. |

Choose **Cancel recording** to stop the microphone without pasting the final text. Words already typed into the field stay there. On [Linux](#linux), you can tap the shortcut to start and stop typing.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/settings-dark.jpg">
  <img src="docs/images/settings-light.jpg" width="100%" alt="Dictation mode, capitalization and punctuation controls alongside a search for speech languages and pack sizes">
</picture>

### Text formatting

Set **First letter** and **Final period** independently. The example in Settings updates as you make changes.

| For an email | For a chat |
| --- | --- |
| Uppercase, final period on | Lowercase, final period off |
| `See you in ten minutes.` | `see you in ten minutes` |

The default is an initial capital and a period. Question marks, exclamation marks and ellipses are preserved. Changes apply to your next dictation. CLI transcripts keep the original recognition output.

### Speech languages

Click the globe to choose your **speech language**. Search by name or code, such as `German` or `ar-EG`. Installed languages appear first. Install a pack, then select a language to use it for the next recording and as the CLI default.

**Interface language** is a separate setting. **System default** uses the first supported language in your system preferences, falling back to English. You can also choose English or Ukrainian directly.

<details>
<summary>Downloading and removing language packs</summary>

- Check the size before choosing **Install**. You can follow progress, cancel a download or choose **Retry** after a failure. Retries start from the beginning.
- Some languages share a pack, including French and German. Check the affected language codes before confirming **Remove**. Switch to a different pack before removing the active one. The bundled pack always stays installed.
- If a selected pack is missing at startup, the app falls back to English. The CLI only accepts installed languages with `--lang`.

</details>

## The TinyASR model

[Telegram trained TinyASR](https://t.me/durov/585) for its own apps and published the speech recognition models on [Hugging Face](https://huggingface.co/TelegramMessenger/TinyASR). TinyASR Desktop is an independent app. Its [build script](engine/build.sh) downloads the model files directly from Telegram’s repository and builds the [Rust recognition engine](https://github.com/dkaraush/tinyasr) maintained by [Dmytro Karaush](https://github.com/dkaraush).

- **Small downloads.** TinyASR uses 4-bit weights (INT4). The bundled model is [33.4 MB compressed](https://huggingface.co/TelegramMessenger/TinyASR/tree/main/models). Additional packs are about 30–40 MB each.
- **Runs on the CPU.** You can dictate on a laptop without a dedicated GPU or a cloud service.
- **Live drafts and a final pass.** In Live preview, you see words as you speak. The engine uses the full phrase to refine the final text and punctuation.
- **Word timestamps.** The [CLI](#cli) can tell you when each word starts and ends, so you can find it in the recording.

The models and engine use the Apache 2.0 license. See the [model card and benchmarks](https://huggingface.co/TelegramMessenger/TinyASR#models--benchmarks) for results by language.

## Installation

### macOS

**macOS 13 or later · Apple Silicon**

1. [Build the app](#build-from-source) and copy `build/darwin-arm64/TinyASR Desktop.app` to Applications. If a [release](https://github.com/kowap/tinyasr-desktop/releases) includes a `.dmg`, you can drag the app from the disk image instead.
2. Launch TinyASR Desktop. Allow **Microphone** to record speech and **Accessibility** to detect the shortcut and paste text.
3. Click **asr** in the menu bar and [try your first dictation](#your-first-dictation).

<details>
<summary>Changing the shortcut or updating a local build</summary>

Under **Settings → Record shortcut**, choose a key or combination from ⌘, ⇧, ⌥, ⌃, fn and F1–F20.

A change in signing identity may trigger another permission prompt. If the warning persists, check that the copy in Applications has access in System Settings. Keep the [same signing identity](#build-from-source) across local builds.

</details>

### Linux

**Tested on GNOME 48+ · Wayland · x86-64**

Install GTK 4.14+ and `wl-clipboard`. The CLI also needs `ffmpeg`. Install a `.deb` or `.rpm` from [Releases](https://github.com/kowap/tinyasr-desktop/releases) if available, or [build the packages](#build-from-source).

Launch **TinyASR Desktop** from the applications menu so GNOME can associate your permissions with the installed app. In **Remote Desktop**, enable **Allow Remote Interaction** and select **Share** to allow pasting. In **Keyboard Shortcuts**, select **Add** or change the shortcut first.

In **Type as you speak**, tap the shortcut once to start and again to stop. A single key without modifiers, such as <kbd>F9</kbd>, also works when held. Keep the cursor in place as words appear.

<details>
<summary>Terminal paste shortcuts and the optional GNOME extension</summary>

TinyASR uses <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>V</kbd> in terminals and <kbd>Ctrl</kbd> + <kbd>V</kbd> elsewhere. If it misses your terminal, set **Settings → Paste with** manually.

For one-click access from the GNOME top bar and background blur, run `tinyasr gnome-extension install`, then log out and back in. To disable the extension, run `tinyasr gnome-extension remove`.

KDE Plasma, X11 and Linux on ARM64 are untested.

</details>

## CLI

Transcribe files offline with `tinyasr transcribe`. The desktop app can be closed.

```sh
tinyasr transcribe voice.m4a
tinyasr transcribe interview.mp3 --lang en --json
tinyasr transcribe - --lang uk < note.wav
```

Use `--lang` to override the selected speech language for one command. Add `--json` for the text, language, duration and word timestamps. A dash in place of a filename reads from standard input.

<details>
<summary>Command location, formats and exit codes</summary>

The Linux package installs the command. On Mac, launching the app creates a link in the first writable directory among `/opt/homebrew/bin`, `/usr/local/bin` and `~/.local/bin`. Add that directory to `PATH` if necessary. TinyASR leaves another program’s existing command untouched.

Run `tinyasr transcribe --help` for supported formats. The CLI reads the entire file into memory. Exit code `0` means success, including empty text for silence. Code `1` means processing failed and `2` means incorrect usage.

</details>

## Privacy and updates

TinyASR Desktop processes audio on your computer and never sends recordings or transcripts to external servers. Once the text is inserted, the receiving app handles it.

**When does TinyASR go online?** Browsing the language catalog and switching between installed languages work offline. Choosing **Install** downloads a [language pack from Hugging Face](https://huggingface.co/TelegramMessenger/TinyASR/tree/main/models). TinyASR checks the archive’s SHA-256 digest before unpacking it. GitHub links open in your browser when you click them.

After pasting, the app restores only the text from your previous clipboard contents.

| System | Location of `config.json` and `models/` |
| --- | --- |
| macOS | `~/Library/Application Support/tinyasr-desktop/` |
| Linux | `$XDG_CONFIG_HOME/tinyasr-desktop/`, usually `~/.config/tinyasr-desktop/` |

Automatic update checks and installations are disabled. Open **Settings → … → View releases on GitHub** to check manually.

## Build from source

Install Go 1.27.5+, Rust with Cargo, Git, `curl`, `gunzip` and a C compiler. On Mac, install the Xcode Command Line Tools. The first build needs an internet connection to fetch the engine and models.

```sh
git clone https://github.com/kowap/tinyasr-desktop.git
cd tinyasr-desktop

go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18
export PATH="$(go env GOPATH)/bin:$PATH"

if [ "$(uname -s)" = Darwin ]; then
  ./scripts/setup-macos-signing.sh
fi

./engine/build.sh
mygo build
```

On Mac, find the app in `build/darwin-arm64/`. On Linux, find the DEB, RPM and archive in `build/linux-amd64/`.

<details>
<summary>Keeping a consistent signing identity on Mac</summary>

[setup-macos-signing.sh](scripts/setup-macos-signing.sh) creates a 10-year self-signed certificate called **TinyASR Desktop Local Signing** and stores its private key in Keychain. Subsequent runs reuse the identity. `mygo build` signs the app and its engine. For development, use `mygo dev -sign "TinyASR Desktop Local Signing"`.

Keep the certificate, key and bundle identifier across builds. Creating a new certificate with the same name changes the signing identity. This setup is for local builds. Use Developer ID and Apple notarization for public distribution.

</details>

<details>
<summary>Tests and roadmap</summary>

- `go test ./...` runs the Go tests.
- `./e2e/run.sh` exercises the app in a headless GNOME session.
- After building the engine, `TINYASR_TEST_DOWNLOAD=1 go test -run TestOfficialPack .` downloads the Arabic pack to a temporary directory and checks that the engine starts.

Planned work includes automatic language detection among installed models, offline pack imports, native Linux clipboard and WAV support, KDE Plasma, X11, Linux ARM64, and Windows versions of the CLI and desktop app.

</details>

## About the project

TinyASR Desktop is an unofficial app for [TinyASR](https://github.com/dkaraush/tinyasr). It uses [MyGo](https://github.com/egoist/mygo) for the interface and [Silero VAD](https://github.com/snakers4/silero-vad) to detect speech.

[GPL-3.0](LICENSE) © 2026 Ruslan · [Third-party licenses](THIRD_PARTY_LICENSES)
