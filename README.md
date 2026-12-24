# ytui — Terminal YouTube Client

[![CI](https://github.com/ab-e1/ytui/actions/workflows/ci.yml/badge.svg)](https://github.com/ab-e1/ytui/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.26+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

Search, browse and watch YouTube without leaving your terminal.

![Browsing search results with a thumbnail preview](docs/images/browse.jpg)

![Watching a video inside the terminal, next to the results](docs/images/watch.jpg)

<sub>Running in Kitty, with sample videos.</sub>

`ytui` is written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea). It leaves searching to [yt-dlp](https://github.com/yt-dlp/yt-dlp), which keeps up with YouTube's changes, and playback to [mpv](https://mpv.io). It needs no account or API key.

## Quick start

On Linux or macOS:

```bash
git clone https://github.com/ab-e1/ytui.git
cd ytui
./install.sh
```

Then:

```bash
ytui "your search"
```

The script shows what it will do and asks before changing anything. See [Installation](#installation) for details.

---

## Features

- 🔍 **Search**: Find YouTube videos directly from your terminal, filter them and load more.
- 🎬 **Seamless Playback**: Stream videos in high quality via `mpv` with full hotkey support (pause, seek, volume).
- 📺 **Video in the Terminal**: Press `v` to watch inside `ytui` while you keep browsing beside it.
- 🎧 **Audio Only**: Listen without video by pressing `a`.
- 🖼️ **Real Thumbnails**: Actual images in Kitty and Ghostty, and sharp block art in every other truecolor terminal.
- 🔗 **Channels and Links**: Press `c` for a channel's videos, or paste a YouTube link into the search box.
- 📋 **Preview Card**: Views, upload date and LIVE status, sized to fit your terminal.
- 🕘 **Local History**: Watched videos are marked with `✓`, and `↑` recalls past searches. Nothing leaves your machine.

---

## Installation

### With the setup script

[`install.sh`](install.sh) works on Fedora, Debian, Ubuntu, Arch, openSUSE and macOS (with [Homebrew](https://brew.sh)). It:

- installs mpv, yt-dlp and [Deno](https://deno.com) (which yt-dlp needs for YouTube) if they are missing
- replaces yt-dlp if it is too old for YouTube
- builds `ytui` and puts it in `~/.local/bin`, downloading Go just for the build if you don't have it

| Command | What it does |
| --- | --- |
| `./install.sh` | Install, or update to the code you have |
| `./install.sh --check` | Report what is installed, missing or out of date |
| `./install.sh --yes` | Don't ask for confirmation |
| `./install.sh --prefix DIR` | Install to `DIR/bin` instead |
| `./install.sh --uninstall` | Remove `ytui` |

**To update**, run `git pull && ./install.sh`.

### By hand

You need [Go](https://go.dev/doc/install) 1.26 or newer to build, and these to run:

| Program | Needed for |
| --- | --- |
| [yt-dlp](https://github.com/yt-dlp/yt-dlp/wiki/Installation) | Searching and playing. Use a recent version; the ones in Debian and Ubuntu are often too old. |
| [mpv](https://mpv.io/installation/) | Playing videos. Watching inside the terminal needs 0.36 or newer. |
| [Deno](https://docs.deno.com/runtime/getting_started/installation/) | Some YouTube videos and formats (used by yt-dlp) |

```bash
go build -o ytui .
mkdir -p ~/.local/bin && mv ytui ~/.local/bin/
```

On Linux, copying links with `y` works best with `wl-clipboard` (Wayland) or `xclip` (X11) installed.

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

Run `./install.sh --check` first: it reports anything missing or out of date.

| Problem | Fix |
| --- | --- |
| Searches or videos suddenly fail | YouTube changes often, so update yt-dlp: run `yt-dlp -U`, or use your package manager if that's where it came from |
| "Sign in to confirm you're not a bot" | YouTube is limiting your network. Wait a while, or turn off your VPN |
| Some videos won't play, or only in low quality | Install [Deno](https://deno.com), which yt-dlp needs for YouTube |
| `ytui: command not found` | Add `~/.local/bin` to your `PATH`; the setup script shows how |
| `v` says it needs mpv 0.36 | Update mpv; `Enter` works with older versions |
| No preview card | Make the window at least 90 columns wide |
| Garbled or missing thumbnails | Try `ytui -g blocks`; it needs a terminal with 24-bit colour |

---

## How it works

| Part | Job |
| --- | --- |
| `internal/ui` | The interface: a single Bubble Tea model |
| `internal/ytdlp` | Runs yt-dlp for searches, and the player |
| `internal/thumb` | Downloads thumbnails and draws them as images or blocks |
| `internal/termvideo` | Plays video inside the terminal: mpv decodes, `ytui` draws the frames |
| `internal/history` | Stores past searches and watched videos |
| `internal/desktop` | Clipboard and web browser |

To run the tests:

```bash
go test ./...
```

---

## License

Released under the [MIT License](LICENSE).
