# ytui improvements: design

**Why:** ytui should be a YouTube client you can rely on daily. Today basic
searching breaks in several ways and the layout overflows the terminal.

## Goals
1. Fix, each with a test: `ytui "query"` never searching; `q` quitting while
   typing; view overflowing the terminal; stale/cancelled searches clobbering
   newer ones; yt-dlp errors hidden; `-t` ignored; list filter unreachable;
   thumbnail downloads outliving their search.
2. Layout fits any terminal size: truncated titles, preview shrinks or hides.
3. Views, upload date (when yt-dlp provides them), LIVE label. Keys: `a` audio
   only, `y` copy link, `o` open in browser, `m` more results, `f` filter,
   `?` help.
4. Local watch and search history: watched marks, `↑` recalls searches, a plain
   file, `-no-history` turns it off.
5. GitHub Actions checks; README updated.

**Non-goals:** Kitty/iTerm2 images (tried and reverted), accounts, downloads,
playlists. **Anti-goal:** a history or thumbnail failure must never block
searching or playing.

**Constraints:** keep Bubble Tea, yt-dlp, mpv, the current look, and no new
runtime dependencies.

## Approaches
- **Improve the existing model in place (chosen):** small diff, keeps the look.
- Rewrite around a new component structure: cleaner on paper, but more risk for
  an app this size.
- Fixes only: smallest, but leaves out the everyday features; not picked.

## Left to the builder
- "More" re-runs the search with a larger N (yt-dlp search has no cursor),
  keeping the selection and cached thumbnails.
- History is JSON at `$XDG_STATE_HOME/ytui/history.json` (default
  `~/.local/state`), mode 0600, capped, written atomically.
- Audio-only passes `--no-video` for mpv; other players get a clear message.
