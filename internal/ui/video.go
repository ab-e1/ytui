package ui

import (
	"fmt"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
	"ytui/internal/model"
	"ytui/internal/termvideo"
	"ytui/internal/thumb"
	"ytui/internal/ytdlp"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// videoPane is a video playing inside ytui.
type videoPane struct {
	video  model.Video
	player player
	status termvideo.Status
	lines  []string // the current frame, nil until the first one

	// area is the space for the picture. The goroutine that draws the frames
	// reads it, so that a resize applies to the very next frame.
	area atomic.Pointer[thumb.Size]
}

// player is a termvideo.Player, or a stand-in for tests.
type player interface {
	Wait() termvideo.Update
	Nudge()
	Close()
	Stopped() <-chan struct{}
	TogglePause()
	Seek(seconds int)
	AddVolume(points int)
}

var startPlayer = func(path, url string) (player, error) { return termvideo.Start(path, url) }

// videoMsg reports news from the player. Lines is nil if the picture is still
// the same.
type videoMsg struct {
	pane   *videoPane
	update termvideo.Update
	lines  []string
	area   *thumb.Size
}

// playHere plays a video inside ytui.
func (m *Model) playHere(video model.Video) tea.Cmd {
	if name := ytdlp.PlayerName(m.player); name != "mpv" {
		m.err = fmt.Errorf("playing here needs mpv, not %s", name)
		return nil
	}
	path, err := exec.LookPath(m.player)
	if err != nil {
		m.err = fmt.Errorf("player '%s' not found in PATH", m.player)
		return nil
	}
	m.stopVideo()
	p, err := startPlayer(path, video.URL)
	if err != nil {
		m.err = err
		return nil
	}
	m.setStatus("")
	m.video = &videoPane{video: video, player: p}
	m.layout()
	return tea.Batch(m.spinner.Tick, m.video.next(m.kitty, nil))
}

// next waits for news and draws the new frame, if any. Only one runs at a time,
// so when drawing is slow, frames are skipped instead of piling up.
func (v *videoPane) next(kitty *thumb.Kitty, drawn *thumb.Size) tea.Cmd {
	return func() tea.Msg {
		u := v.player.Wait()
		msg := videoMsg{pane: v, update: u, area: drawn}
		area := v.area.Load()
		if u.Frame == nil || u.Done || (!u.Fresh && area == drawn) {
			return msg
		}
		msg.area = area
		size := thumb.FitImage(u.Frame.Width, u.Frame.Height, area.Cols, min(area.Rows, thumb.MaxRows))
		if kitty != nil {
			msg.lines, _ = kitty.UploadRGB(u.Frame.Payload, u.Frame.Width, u.Frame.Height, size)
		} else if img, err := u.Frame.RGBA(); err == nil {
			msg.lines = thumb.Blocks(img, size)
		}
		return msg
	}
}

func (m *Model) handleVideo(msg videoMsg) tea.Cmd {
	if msg.pane != m.video {
		return nil // stopped in the meantime
	}
	m.video.status = msg.update.Status
	if msg.lines != nil {
		m.video.lines = msg.lines
	}
	if msg.update.Done {
		m.stopVideo()
		if msg.update.Err != nil {
			m.err = msg.update.Err
		}
		return nil
	}
	return m.video.next(m.kitty, msg.area)
}

// stopVideo ends the video playing inside ytui, if any.
func (m *Model) stopVideo() {
	if m.video == nil {
		return
	}
	v := m.video
	v.player.Close()
	m.video = nil
	m.theater = false
	m.layout()
	m.resetPreview() // the frames have pushed it out of the terminal's memory
	m.setStatus("Finished playback")
	if v.lines != nil {
		m.noteHistory(m.history.MarkWatched(v.video.ID))
	}
}

// Close ends whatever is still running. Call it when the program has finished,
// for any reason, so that no sound keeps playing.
func (m Model) Close() {
	if m.video == nil {
		return
	}
	m.video.player.Close()
	select {
	case <-m.video.player.Stopped():
	case <-time.After(3 * time.Second):
	}
}

// handleVideoKey handles the keys that control the video. Others are left to
// the list, unless the video hides it.
func (m *Model) handleVideoKey(msg tea.KeyMsg) (cmd tea.Cmd, handled bool) {
	p := m.video.player
	switch {
	case key.Matches(msg, keys.Pause):
		p.TogglePause()
	case key.Matches(msg, keys.Rewind):
		p.Seek(-5)
	case key.Matches(msg, keys.Forward):
		p.Seek(5)
	case key.Matches(msg, keys.Quieter):
		p.AddVolume(-5)
	case key.Matches(msg, keys.Louder):
		p.AddVolume(5)
	case key.Matches(msg, keys.Stop):
		m.stopVideo()
	case key.Matches(msg, keys.Help):
		m.showHelp = true
	case key.Matches(msg, keys.Theater):
		m.theater = !m.theater && m.split()
		m.layout()
	case key.Matches(msg, keys.Back) && m.theater:
		m.theater = false
		m.layout()
	case key.Matches(msg, keys.Back) && m.fullVideo():
		m.stopVideo()
	default:
		return nil, m.fullVideo()
	}
	return nil, true
}

func (m Model) videoLoading() bool { return m.video != nil && m.video.lines == nil }

// fullVideo reports whether the video hides the list.
func (m Model) fullVideo() bool { return m.theater || !m.split() }

func (m Model) videoWidth() int {
	if m.fullVideo() {
		return m.width
	}
	return m.width * 68 / 100
}

// Lines below the picture: the title and the progress bar.
const videoFooter = 2

// layoutVideo tells the video how much space its picture has.
func (m *Model) layoutVideo() {
	if m.video == nil {
		return
	}
	area := thumb.Size{Cols: max(m.videoWidth(), 1), Rows: max(m.bodyHeight()-videoFooter, 1)}
	if old := m.video.area.Load(); old == nil || *old != area {
		m.video.area.Store(&area)
		m.video.player.Nudge() // redraw even while paused
	}
}

func (m Model) videoView() string {
	v, width := m.video, m.videoWidth()
	rows := max(m.bodyHeight()-videoFooter, 1)

	picture := strings.Join(v.lines, "\n")
	if v.lines == nil {
		picture = m.spinner.View() + "Loading video..."
	}
	// The picture may still have its size from before a resize.
	picture = lipgloss.Place(width, rows, lipgloss.Center, lipgloss.Center, fit(picture, width, rows))
	title := cardTitleStyle.Render(ansi.Truncate(v.video.Title, width, "…"))
	return picture + "\n" + title + "\n" + progress(v.status, width)
}

func progress(s termvideo.Status, width int) string {
	icon := "▶"
	switch {
	case s.Paused:
		icon = "⏸"
	case s.Buffering:
		icon = "…"
	}
	left := fmt.Sprintf("%s %s ", icon, clock(s.Position))
	right := fmt.Sprintf(" vol %d%%", s.Volume)
	if s.Duration > 0 {
		right = " " + clock(s.Duration) + " " + right
	}
	bar := ""
	if n := width - lipgloss.Width(left+right); n >= 5 && s.Duration > 0 {
		done := min(n*s.Position/s.Duration, n)
		bar = keyStyle.Render(strings.Repeat("━", done)) + helpStyle.Render(strings.Repeat("─", n-done))
	}
	return ansi.Truncate(left+bar+right, width, "")
}

func clock(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
