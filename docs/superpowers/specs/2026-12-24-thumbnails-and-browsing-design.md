# Better thumbnails and browsing: design

**Why:** thumbnails should look as good as the terminal allows, without the
lingering images and scrolling that got the earlier Kitty support reverted.

## Thumbnails
- **Kitty and Ghostty: real pixels** through Unicode placeholders. The image is
  tied to ordinary text cells, so redraws move and erase it like text. The
  reverted version drew images over the screen, which Bubble Tea can't track.
- **Everywhere else: sharper blocks.** Each cell uses whichever block character
  best matches the picture, averaged in linear light. No contrast or saturation
  tricks: those were tried and reverted.
- iTerm2 and Sixel images can't be tied to text cells, so they aren't used.
- The preview grows with the terminal. A quick version shows immediately, and
  a sharper download replaces it once the selection rests.
- `-g auto|kitty|blocks` overrides detection; `-t off` hides thumbnails. tmux
  uses blocks unless `-g kitty` is given, as it blocks images by default.

## Browsing
- `c` lists the selected video's channel; `esc` goes back to where you were.
- Pasting a YouTube link in the search box opens that video, playlist or channel.
- The card shows the description when there is room.
