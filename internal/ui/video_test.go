package ui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"ytui/internal/termvideo"
	"ytui/internal/thumb"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type fakePlayer struct {
	update termvideo.Update
	calls  []string
	closed bool
}

func (p *fakePlayer) Wait() termvideo.Update {
	u := p.update
	p.update.Fresh = false
	return u
}
func (p *fakePlayer) Nudge() {}
func (p *fakePlayer) Close() { p.closed = true }
func (p *fakePlayer) Stopped() <-chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}
func (p *fakePlayer) TogglePause() { p.calls = append(p.calls, "pause") }
func (p *fakePlayer) Seek(n int) {
	p.calls = append(p.calls, map[int]string{5: "forward", -5: "back"}[n])
}
func (p *fakePlayer) AddVolume(n int) {
	p.calls = append(p.calls, map[int]string{5: "louder", -5: "quieter"}[n])
}

func testFrame(w, h int) *termvideo.Frame {
	raw := bytes.Repeat([]byte{200, 30, 90}, w*h)
	return &termvideo.Frame{Width: w, Height: h, Payload: base64.StdEncoding.AppendEncode(nil, raw)}
}

// playing returns a model with a video whose first frame is on screen.
func playing(t testing.TB, width, height int) (Model, *fakePlayer) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mpv"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	p := &fakePlayer{update: termvideo.Update{
		Frame: testFrame(64, 36), Fresh: true,
		Status: termvideo.Status{Position: 65, Duration: 130, Volume: 80},
	}}
	old := startPlayer
	startPlayer = func(string, string) (player, error) { return p, nil }
	t.Cleanup(func() { startPlayer = old })

	m, _ := send(withResults(videos(5)), tea.WindowSizeMsg{Width: width, Height: height})
	m, _ = press(m, "v")
	if m.video == nil {
		t.Fatal(m.err)
	}
	m, _ = send(m, m.video.next(nil, nil)())
	return m, p
}

func TestVideoBesideList(t *testing.T) {
	m, p := playing(t, 140, 40)
	view := m.View()
	for _, want := range []string{"▄", "1:05", "2:10", "vol 80%", "Video 3"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q is missing from the view", want)
		}
	}

	for _, c := range []struct{ key, want string }{{" ", "pause"}, {"right", "forward"}, {"left", "back"}, {"+", "louder"}, {"-", "quieter"}} {
		p.calls = nil
		if m, _ = press(m, c.key); len(p.calls) != 1 || p.calls[0] != c.want {
			t.Errorf("%q did %v", c.key, p.calls)
		}
	}
	if m, _ = press(m, "down"); selectedID(m) != "id1" {
		t.Error("the list should stay usable")
	}

	m, _ = press(m, "s")
	if !p.closed || m.video != nil || !m.history.Watched("id0") || m.history.Watched("id1") {
		t.Error("s should stop the video and mark it as watched")
	}
}

func TestVideoTakesWholeWidth(t *testing.T) {
	m, p := playing(t, 140, 40)
	m, _ = press(m, "t")
	if strings.Contains(m.View(), "Video 3") {
		t.Error("t should hide the list")
	}
	if m, _ = press(m, "esc"); m.video == nil || !strings.Contains(m.View(), "Video 3") {
		t.Error("esc should bring the list back and keep playing")
	}

	m, p = playing(t, 70, 24) // no room for a list
	m, _ = press(m, "down", "enter")
	if selectedID(m) != "id0" || p.closed {
		t.Error("keys must not act on a hidden list")
	}
	if m, _ = press(m, "esc"); !p.closed || m.video != nil {
		t.Error("esc should stop the video")
	}
}

func TestVideoFitsWindow(t *testing.T) {
	m, p := playing(t, 140, 40)
	for _, theater := range []bool{false, true} {
		m.theater = theater
		for _, w := range []int{1, 20, 89, 90, 200} {
			for _, h := range []int{1, 8, 24, 60} {
				m, _ := send(m, tea.WindowSizeMsg{Width: w, Height: h})
				check := func(when string) {
					if gw, gh := lipgloss.Size(m.View()); gw > w || gh > h {
						t.Errorf("%s: %dx%d in a %dx%d window", when, gw, gh, w, h)
					}
				}
				check("before the redraw")
				p.update.Fresh = false // as if paused: the resize alone must redraw
				msg := m.video.next(nil, nil)().(videoMsg)
				if msg.lines == nil {
					t.Error("a resize should redraw a paused video")
				}
				m, _ = send(m, msg)
				check("after the redraw")
			}
		}
	}
}

func TestVideoErrorIsShown(t *testing.T) {
	m, _ := playing(t, 140, 40)
	m, _ = send(m, videoMsg{pane: m.video, update: termvideo.Update{Done: true, Err: errors.New("mpv: unavailable")}})
	if m.video != nil || !strings.Contains(m.View(), "mpv: unavailable") {
		t.Error("the error should be shown in place of the video")
	}
	m.player = "vlc"
	if m, _ = press(m, "v"); m.err == nil || !strings.Contains(m.err.Error(), "needs mpv") {
		t.Errorf("got %v", m.err)
	}
}

func TestLateNewsFromStoppedVideo(t *testing.T) {
	m, _ := playing(t, 140, 40)
	old := m.video
	m, _ = press(m, "down", "v")
	if m, cmd := send(m, videoMsg{pane: old, update: termvideo.Update{Done: true}}); m.video == nil || cmd != nil {
		t.Error("the end of the old video must not stop the new one")
	}
}

func TestVideoUsesRealImages(t *testing.T) {
	m, p := playing(t, 140, 40)
	var term bytes.Buffer
	p.update.Fresh = true
	m, _ = send(m, m.video.next(thumb.NewKitty(&term, false), nil)())
	if !strings.Contains(m.View(), "\U0010EEEE") || !strings.Contains(term.String(), "f=24,s=64,v=36") {
		t.Error("frames should be shown as real images")
	}
}

func BenchmarkVideoFrameBlocks(b *testing.B) {
	m, p := playing(b, 200, 55)
	p.update.Frame = testFrame(640, 360)
	for b.Loop() {
		p.update.Fresh = true
		m, _ = send(m, m.video.next(nil, nil)())
		_ = m.View()
	}
}

func BenchmarkVideoView(b *testing.B) {
	m, _ := playing(b, 200, 55)
	for b.Loop() {
		_ = m.View()
	}
}
