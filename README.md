# ytui — Terminal YouTube Client

[![Go Version](https://img.shields.io/badge/go-1.26+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

A portable, open-source terminal YouTube client written in Go using [Bubble Tea](https://github.com/charmbracelet/bubbletea), [yt-dlp](https://github.com/yt-dlp/yt-dlp), and [mpv](https://mpv.io).

Designed as a reliable, zero-maintenance replacement for broken YouTube TUIs. Instead of maintaining fragile Innertube scrapers that get IP-blocked, `ytui` leverages `yt-dlp` for maintained search metadata extraction and seamlessly hands off video streaming to `mpv`.

---

## Features

- 🔍 **Instant Search**: Search YouTube videos directly from your terminal.
- 🎬 **Seamless Playback**: Stream videos in high quality via `mpv` with full hotkey support (pause, seek, volume).
- 📺 **Video in the Terminal**: Press `v` to watch inside `ytui` while you keep browsing beside it.
- 🎧 **Audio Only**: Listen without video by pressing `a`.
- 🖼️ **Real Thumbnails**: Actual images in Kitty and Ghostty, and sharp block art in every other truecolor terminal.
- 🔗 **Channels and Links**: Press `c` for a channel's videos, or paste a YouTube link into the search box.
- 📋 **Preview Card**: Views, upload date and LIVE status, sized to fit your terminal.
- 🕘 **Local History**: Watched videos are marked with `✓`, and `↑` recalls past searches. Nothing leaves your machine.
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
git clone https://github.com/ab-e1/ytui.git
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
ytui -n 25 -m vlc "golang tutorial"
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-n` | `15` | Results per search, and per press of `m` |
| `-m` | `mpv` | Media player binary |
| `-t` | `auto` | Largest preview thumbnail: `auto` (as big as fits), `small`, `medium`, `large` or `off` |
| `-g` | `auto` | How to draw thumbnails: `auto`, `kitty` (real images) or `blocks` |
| `-no-history` | off | Don't read or save search and watch history |

The preview card appears in terminals at least 90 columns wide.

### Thumbnails

In [Kitty](https://sw.kovidgoyal.net/kitty/) (0.28 or newer) and [Ghostty](https://ghostty.org), `ytui` shows real images automatically. Other terminals get block characters; a bigger window or smaller font gives more detail.

### Video in the Terminal

Kitty and Ghostty show real video; other truecolor terminals show it with block characters. The picture is at most 640x360, to keep the terminal responsive, so use `Enter` for full quality. If the terminal can't keep up, frames are skipped and the sound stays in sync. This works best locally: over SSH, sound plays on the remote machine. It isn't available on Windows.

### tmux

tmux blocks images by default. To see them there, add `set -g allow-passthrough on` to `~/.tmux.conf`, restart tmux, and run `ytui -g kitty` from Kitty or Ghostty.

### Keyboard Controls

| Key | Action |
| --- | --- |
| `/` | New search |
| `Enter` | Submit search **OR** play the selected video |
| `v` | Play inside `ytui` (needs `mpv` 0.36 or newer) |
| `a` | Play audio only (needs `mpv`) |
| `c` | List the channel's videos (`Esc` goes back) |
| `m` | Load more results |
| `f` | Filter the results |
| `y` | Copy the video link |
| `o` | Open the video in your browser |
| `↑` / `↓` or `k` / `j` | Move through the list; in the search box, `↑` / `↓` browse past searches |
| `←` / `→` or `h` / `l` | Previous / next page |
| `Esc` | Cancel a running search, clear the filter, leave a channel, or switch between results and search box |
| `?` | Show all keys |
| `q` | Quit (types a "q" while you are entering text) |
| `Ctrl+C` | Quit from anywhere |

While a video plays inside `ytui`:

| Key | Action |
| --- | --- |
| `Space` | Pause or resume |
| `←` / `→` | Back / forward 5 seconds |
| `-` / `+` | Volume |
| `t` | Switch between full width and beside the list |
| `s` | Stop |

In the separate `mpv` window, standard `mpv` hotkeys apply (`Space` to pause, `←`/`→` to seek, `q` to return to `ytui`).

---

### History

Searches and watched videos are stored in `$XDG_STATE_HOME/ytui/history.json` (usually `~/.local/state/ytui/history.json`), readable only by you. Delete the file to clear them.

### Troubleshooting

`ytui` shows yt-dlp's own error message when a search fails. YouTube changes often, so the usual fix is to update yt-dlp.

---

## Architecture & Design Decisions

- **Subprocess Search**: Offloads YouTube's fragile innertube cipher and anti-bot updates to `yt-dlp`.
- **Bubble Tea State Machine**: Clean separation of models, update message handlers, and LipGloss renderers.
- **Process Suspension**: Handled via `tea.ExecProcess` to yield terminal control to `mpv` safely.

---

## License

Released under the [MIT License](LICENSE).
