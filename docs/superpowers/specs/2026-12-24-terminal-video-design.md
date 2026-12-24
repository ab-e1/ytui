# Video in the terminal: design

**Why:** watch a video without leaving ytui, and keep browsing beside it.

- `v` plays the selected video inside ytui, with the list on the right.
  `Enter` still opens the normal mpv window, which always looks better.
- mpv does the playing: decoding, sound and timing. It runs with
  `--vo=kitty` into a pipe instead of the terminal, and ytui draws the frames
  itself. Two programs writing to one terminal would corrupt each other.
- Drawing reuses the thumbnail code: real images in Kitty and Ghostty, block
  characters elsewhere. If the terminal can't keep up, frames are skipped and
  sound stays in sync.
- Keys go to mpv over its JSON IPC socket.
- Terminals narrower than 90 columns, or `t`, give the video the whole area.
- Needs mpv 0.36 or newer. Not available on Windows, where mpv lacks this
  output.

**Not included:** recommendations and questions about the video.
