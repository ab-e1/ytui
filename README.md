# ytui — Terminal YouTube Client

[![Go Version](https://img.shields.io/badge/go-1.26+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

A portable, open-source terminal YouTube client written in Go using [Bubble Tea](https://github.com/charmbracelet/bubbletea), [yt-dlp](https://github.com/yt-dlp/yt-dlp), and [mpv](https://mpv.io).

Designed as a reliable, zero-maintenance replacement for broken YouTube TUIs. Instead of maintaining fragile Innertube scrapers that get IP-blocked, `ytui` leverages `yt-dlp` for maintained search metadata extraction and seamlessly hands off video streaming to `mpv`.

---

## Features

- 🔍 **Instant Search**: Search YouTube videos directly from your terminal.
- 🎬 **Seamless Playback**: Stream videos in high quality via `mpv` with full hotkey support (pause, seek, volume).
- 🎨 **Modern Aesthetics**: Built with Charm's Bubble Tea and Lip Gloss design system.
- 🛡️ **Zero TTY Corruption**: Clean process handover using `tea.ExecProcess`—`mpv` never breaks your terminal buffer or raw mode.
- ⚡ **Lightweight & Portable**: Single static Go binary with no Python runtime required inside the app.

---

## Prerequisites

`ytui` requires the following command-line tools installed and available in your `$PATH`:

1. **Go** (1.26+): [Install Go](https://go.dev/doc/install)
2. **yt-dlp**: `sudo dnf install yt-dlp` or `pip install yt-dlp`
3. **mpv**: `sudo dnf install mpv`

---

## Installation

```bash
git clone https://github.com/<your-username>/ytui.git
cd ytui
go build -o ytui .
```

Move the binary to your `$PATH` (optional):
```bash
sudo mv ytui /usr/local/bin/
```

---

## Usage

```bash
# Launch interactive search interface
ytui

# Launch directly with an initial query
ytui "gophercon 2025"

# Specify result count limit and custom player
ytui -n 25 -m mpv "golang tutorial"
```

### Keyboard Controls

| Key | Action |
| --- | --- |
| `/` | Focus search bar |
| `Enter` | Submit search query **OR** Play selected video |
| `Esc` | Cancel running search **OR** clear input focus |
| `↑` / `↓` or `k` / `j` | Navigate video list |
| `q` or `Ctrl+C` | Quit `ytui` |

During video playback, standard `mpv` hotkeys apply (`Space` to pause, `←`/`→` to seek, `q` to return to `ytui`).

---

## Architecture & Design Decisions

- **Subprocess Search**: Offloads YouTube's fragile innertube cipher and anti-bot updates to `yt-dlp`.
- **Bubble Tea State Machine**: Clean separation of models, update message handlers, and LipGloss renderers.
- **Process Suspension**: Handled via `tea.ExecProcess` to yield terminal control to `mpv` safely.

---

## License

Released under the [MIT License](LICENSE).
