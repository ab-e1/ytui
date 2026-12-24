# ytui improvements Implementation Plan

**Goal:** Fix the broken basics and add the approved everyday features.
**Architecture:** Keep the single Bubble Tea model. Move sizing into one
`layout` step, tag every search with a sequence number, and put history and
clipboard/browser access in their own small packages.
**Tech Stack:** Go, Bubble Tea v1, yt-dlp, mpv.
**Spec:** `docs/superpowers/specs/2026-12-24-ytui-improvements-design.md`

## Global Constraints
- Keep the current look; no new runtime dependencies.
- History or thumbnail failures never block searching or playing.

## Review Focus (each pinned by a test)
- Titles with escape codes, CJK or emoji: sanitised, truncated by cell width.
- Tiny or resized terminals: the view never exceeds the window.
- Corrupt history file: set aside, app still starts.
- Two ytui windows open: neither loses the other's history.
- "More" while a filter is active, or when nothing more exists.

## Tasks
- [x] 1. `internal/model`: `Views`, `Watching`, `Uploaded`, `Live`, `Upcoming`;
  `FormatCount`, `FormatAge`; text sanitising; only http(s) URLs.
- [x] 2. `internal/ytdlp`: `SearchCmd(ctx, seq, query, limit)`, real stderr
  errors, `PlayVideoCmd(player, url, audioOnly)`.
- [x] 3. `internal/thumb`: `Fetch(ctx, id, fallback)`; rendering is separate so
  the preview can be resized; `SizesUpTo(name)`.
- [x] 4. `internal/history`: `Open(path)`, `AddSearch`, `MarkWatched`,
  `Watched`, `Searches`; an empty path means memory only.
- [x] 5. `internal/desktop`: `Copy`, `OpenURL`.
- [x] 6. `internal/ui`: search lifecycle, layout, keys, preview, help.
- [x] 7. `main.go` flags, CI workflow, README; run the real binary in tmux.
