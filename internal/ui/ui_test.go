package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"ytui/internal/history"
	"ytui/internal/model"
	"ytui/internal/thumb"
	"ytui/internal/ytdlp"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func newModel(query string) Model {
	return NewModel(Options{Query: query, Limit: 5, Player: "mpv", ThumbCols: 48})
}

func send(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func press(m Model, names ...string) (Model, tea.Cmd) {
	special := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "up": tea.KeyUp, "down": tea.KeyDown, "ctrl+c": tea.KeyCtrlC}
	var cmd tea.Cmd
	for _, name := range names {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
		if k, ok := special[name]; ok {
			msg = tea.KeyMsg{Type: k}
		}
		m, cmd = send(m, msg)
	}
	return m, cmd
}

// collect runs a command, and any it batches, returning all their messages.
func collect(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var msgs []tea.Msg
		for _, c := range batch {
			msgs = append(msgs, collect(c)...)
		}
		return msgs
	}
	return []tea.Msg{msg}
}

func quits(cmd tea.Cmd) bool {
	for _, msg := range collect(cmd) {
		if _, ok := msg.(tea.QuitMsg); ok {
			return true
		}
	}
	return false
}

func videos(n int) []model.Video {
	out := make([]model.Video, n)
	for i := range out {
		id := fmt.Sprintf("id%d", i)
		out[i] = model.Video{ID: id, Title: fmt.Sprintf("Video %d", i), Channel: "Chan", Duration: "1:00", URL: "https://x/" + id, ChannelURL: "https://www.youtube.com/channel/UC1"}
	}
	return out
}

func withResults(vs []model.Video) Model {
	m := newModel("cats")
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: "cats", Videos: vs})
	return m
}

func selectedID(m Model) string { return m.list.SelectedItem().(model.Video).ID }

func TestInitialQueryRunsSearch(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho '{\"id\":\"a\",\"title\":\"A\"}'\n"
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	m := newModel("cats")
	for _, msg := range collect(m.Init()) {
		m, _ = send(m, msg)
	}
	if m.state != StateResults || len(m.list.Items()) != 1 {
		t.Fatalf("state %v with %d items, err %v", m.state, len(m.list.Items()), m.err)
	}
}

func TestQIsTextWhileTyping(t *testing.T) {
	m, cmd := press(newModel(""), "q")
	if m.textInput.Value() != "q" || quits(cmd) {
		t.Error("q should be typed into the search box")
	}
	if _, cmd = press(m, "ctrl+c"); !quits(cmd) {
		t.Error("ctrl+c should always quit")
	}

	m, _ = press(withResults(videos(3)), "f", "q")
	if m.list.FilterValue() != "q" {
		t.Error("q should be typed into the filter")
	}
	if _, cmd = press(withResults(videos(3)), "q"); !quits(cmd) {
		t.Error("q should quit from the results")
	}
}

func TestLateReplyFromCancelledSearchIsIgnored(t *testing.T) {
	m := newModel("old")
	old := m.searchSeq
	m, _ = press(m, "esc")
	m.textInput.SetValue("new")
	m, _ = press(m, "enter")

	for _, msg := range []ytdlp.SearchResultMsg{
		{Seq: old, Query: "old", Err: context.Canceled},
		{Seq: old, Query: "old", Videos: videos(2)},
	} {
		m, _ = send(m, msg)
		if m.state != StateSearching || m.err != nil || m.activeQuery != "new" {
			t.Fatalf("old reply disturbed the new search: state %v err %v", m.state, m.err)
		}
	}
}

func TestSearchErrorIsShown(t *testing.T) {
	m := newModel("cats")
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Err: errors.New("bot check")})
	if m.state != StateSearchInput || !strings.Contains(m.View(), "bot check") {
		t.Error("the error should be visible and the search box focused")
	}
}

func TestNewSearchCancelsThumbnails(t *testing.T) {
	m := withResults(videos(2))
	first := m.thumbCtx
	m.startSearch("dogs", "dogs")
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: "dogs", Videos: videos(1)})
	if first.Err() == nil || m.thumbCtx.Err() != nil {
		t.Error("only the old search's downloads should be cancelled")
	}
}

func TestViewAlwaysFitsWindow(t *testing.T) {
	nasty := videos(20)
	for i := range nasty {
		nasty[i].Title = strings.Repeat("長いタイトル 🎬 long ", 15)
		nasty[i].Channel = strings.Repeat("channel", 20)
		nasty[i].Uploaded = time.Now().AddDate(-1, 0, 0)
		nasty[i].Views = 1e6
		nasty[i].Description = strings.Repeat("説明 word ", 60)
		nasty[i].Live = i%2 == 0
	}
	img := image.NewRGBA(image.Rect(0, 0, 32, 18))

	results := withResults(nasty)
	results, _ = send(results, ThumbMsg{VideoID: "id0", Image: img})
	filtering, _ := press(results, "f", "x")
	help, _ := press(results, "?")
	failed := withResults(nasty)
	failed.err = errors.New(strings.Repeat("very long\nerror ", 40))
	typing := newModel("")
	typing.textInput.SetValue(strings.Repeat("query ", 25))

	for name, m := range map[string]Model{
		"results": results, "filtering": filtering, "help": help, "failed": failed,
		"typing": typing, "searching": newModel(strings.Repeat("long query ", 20)),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Both sides of every layout threshold, plus the extremes.
			for _, w := range []int{1, 10, 40, 80, 89, 90, 91, 120, 220} {
				for _, h := range []int{1, 5, 11, 12, 13, 24, 29, 30, 31, 60} {
					m, _ := send(m, tea.WindowSizeMsg{Width: w, Height: h})
					if gw, gh := lipgloss.Size(m.View()); gw > w || gh > h {
						t.Fatalf("view is %dx%d in a %dx%d window", gw, gh, w, h)
					}
				}
			}
		})
	}
}

func TestFooterVisibleOnStandardTerminals(t *testing.T) {
	for _, s := range [][2]int{{80, 24}, {120, 24}, {120, 40}} {
		m, _ := send(withResults(videos(20)), tea.WindowSizeMsg{Width: s[0], Height: s[1]})
		lines := strings.Split(m.View(), "\n")
		if len(lines) != s[1] || !strings.Contains(lines[len(lines)-1], "quit") || !strings.Contains(m.View(), "Found 20 results") {
			t.Errorf("%v: footer missing from %d-line view", s, len(lines))
		}
	}
}

func TestPreviewFollowsSelectionAndSize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 18))
	m, _ := send(withResults(videos(3)), tea.WindowSizeMsg{Width: 160, Height: 50})
	m, _ = send(m, ThumbMsg{VideoID: "id0", Image: img})
	m, _ = send(m, ThumbMsg{VideoID: "id1", Image: img})
	if m.preview.target != (previewTarget{"id0", thumb.Size{Cols: 48, Rows: 14}}) {
		t.Errorf("unexpected preview %v %v", m.preview.target.id, m.preview.target.size)
	}
	m, _ = press(m, "down")
	m, _ = send(m, tea.WindowSizeMsg{Width: 120, Height: 24})
	if m.preview.target.id != "id1" || m.preview.target.size.Cols >= 48 || !strings.Contains(m.View(), "▄") {
		t.Errorf("preview should shrink and stay visible: %v %v", m.preview.target.id, m.preview.target.size)
	}
}

func TestFilter(t *testing.T) {
	m, _ := press(withResults(videos(12)), "f")
	var cmd tea.Cmd
	for _, r := range []string{"1", "1"} {
		m, cmd = press(m, r)
		for _, msg := range collect(cmd) {
			m, _ = send(m, msg)
		}
	}
	m, _ = press(m, "enter")
	if got := len(m.list.VisibleItems()); got != 1 || selectedID(m) != "id11" {
		t.Fatalf("filter shows %d items", got)
	}
	m, _ = press(m, "esc")
	if m.state != StateResults || len(m.list.VisibleItems()) != 12 {
		t.Error("esc should first clear the filter")
	}
	if m, _ = press(m, "esc"); m.state != StateSearchInput {
		t.Error("the next esc should return to the search box")
	}
}

func TestLoadMore(t *testing.T) {
	m, _ := press(withResults(videos(5)), "down", "down")
	m, cmd := press(m, "m")
	if cmd == nil || !m.loadingMore || m.state != StateResults {
		t.Fatal("m should load more in the background")
	}
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: "cats", Videos: videos(9)})
	if len(m.list.Items()) != 9 || selectedID(m) != "id2" || m.results.requested != 10 {
		t.Fatalf("%d items, selected %s, requested %d", len(m.list.Items()), selectedID(m), m.results.requested)
	}

	m, _ = press(m, "m")
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: "cats", Videos: videos(9)})
	if m.statusMsg != "No more results" {
		t.Errorf("status %q", m.statusMsg)
	}

	m, _ = press(m, "m", "esc")
	if m.loadingMore || m.state != StateResults {
		t.Error("esc should cancel loading and stay on the results")
	}
}

func TestLoadMoreKeepsFilteredSelection(t *testing.T) {
	m := withResults(videos(12))
	m.list.SetFilterText("Video 1")
	m.selectVideo("id11")
	m, _ = press(m, "m")
	m, cmd := send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: "cats", Videos: videos(14)})
	m.cancelThumbs() // no downloads in tests
	for _, msg := range collect(cmd) {
		m, _ = send(m, msg)
	}
	if m.list.FilterState() != list.FilterApplied || selectedID(m) != "id11" {
		t.Errorf("selected %s", selectedID(m))
	}
}

func TestWatchedOnlyAfterSuccessfulPlayback(t *testing.T) {
	m := withResults(videos(2))
	m, _ = send(m, ytdlp.PlayFinishedMsg{Video: videos(2)[0], Err: errors.New("mpv: exit status 2")})
	if m.history.Watched("id0") || m.err == nil {
		t.Error("a failed playback isn't watched")
	}
	m, _ = send(m, ytdlp.PlayFinishedMsg{Video: videos(2)[0]})
	if !m.history.Watched("id0") || !strings.Contains(m.View(), "✓") {
		t.Error("a finished playback should be marked")
	}
}

func TestRecallSearches(t *testing.T) {
	store, _ := history.Open("")
	store.AddSearch("first")
	store.AddSearch("second")
	m := NewModel(Options{Limit: 5, Player: "mpv", History: store})
	m, _ = press(m, "d")
	for _, step := range []struct{ key, want string }{
		{"up", "second"}, {"up", "first"}, {"up", "first"}, {"down", "second"}, {"down", "d"}, {"down", "d"},
	} {
		if m, _ = press(m, step.key); m.textInput.Value() != step.want {
			t.Fatalf("after %s: %q, want %q", step.key, m.textInput.Value(), step.want)
		}
	}
}

func TestCopyAndOpen(t *testing.T) {
	m := withResults(videos(2))
	var copied, opened string
	m.copyText = func(s string) (bool, error) { copied = s; return false, nil }
	m.openURL = func(s string) error { opened = s; return errors.New("no browser") }

	m, cmd := press(m, "y")
	m, _ = send(m, cmd())
	if copied != "https://x/id0" || !strings.Contains(m.statusMsg, "Copied") {
		t.Errorf("copied %q, status %q", copied, m.statusMsg)
	}
	m, cmd = press(m, "o")
	m, _ = send(m, cmd())
	if opened != "https://x/id0" || m.err == nil {
		t.Errorf("opened %q, err %v", opened, m.err)
	}
}

func TestSharpPreviewAfterRest(t *testing.T) {
	var term bytes.Buffer
	m := withResults(videos(3))
	m.kitty = thumb.NewKitty(&term, false)
	img := image.NewRGBA(image.Rect(0, 0, 32, 18))
	m, _ = send(m, tea.WindowSizeMsg{Width: 160, Height: 50})
	m, _ = send(m, ThumbMsg{VideoID: "id0", Image: img})
	m, _ = send(m, ThumbMsg{VideoID: "id1", Image: img})

	// Moving on before the selection rests uploads nothing.
	old := m.preview.seq
	m, _ = press(m, "down")
	if _, cmd := send(m, previewRestedMsg{old}); cmd != nil {
		t.Error("a selection that was passed over should be left alone")
	}
	if !strings.Contains(m.View(), "▄") {
		t.Error("blocks should show until the real image is ready")
	}

	m, _ = send(m, previewRestedMsg{m.preview.seq})
	m, cmd := send(m, sharpThumbMsg{VideoID: "id1", Image: img})
	for _, msg := range collect(cmd) {
		m, _ = send(m, msg)
	}
	if !strings.Contains(m.View(), "\U0010EEEE") || !strings.Contains(term.String(), "\x1b_G") {
		t.Error("the real image should replace the blocks")
	}

	// The late quick image must not undo it, and playback must renew it.
	m, _ = send(m, ThumbMsg{VideoID: "id1", Image: img})
	if !strings.Contains(m.View(), "\U0010EEEE") {
		t.Error("the real image was lost")
	}
	seq := m.preview.seq
	m, _ = send(m, ytdlp.PlayFinishedMsg{Video: videos(3)[1]})
	if m.preview.seq == seq || strings.Contains(m.View(), "\U0010EEEE") {
		t.Error("the image should be uploaded again after playback")
	}
}

func TestChannelAndBack(t *testing.T) {
	m, _ := press(withResults(videos(5)), "down", "down")
	m, _ = press(m, "c")
	if m.activeQuery != "https://www.youtube.com/channel/UC1/videos" {
		t.Fatalf("searching %q", m.activeQuery)
	}
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Query: m.activeQuery, Videos: videos(2)})
	if len(m.list.Items()) != 2 || !strings.Contains(m.View(), "Videos from Chan") {
		t.Error("the channel's videos should be listed")
	}
	if n := len(m.history.Searches()); n != 1 {
		t.Errorf("channels aren't searches, but history has %d entries", n)
	}
	m, _ = press(m, "esc")
	if len(m.list.Items()) != 5 || selectedID(m) != "id2" || m.results.query != "cats" {
		t.Errorf("esc should restore the results: %d items, %s", len(m.list.Items()), selectedID(m))
	}
	if m, _ = press(m, "esc"); m.state != StateSearchInput {
		t.Error("the next esc should return to the search box")
	}
}

func TestFailedChannelKeepsResults(t *testing.T) {
	m, _ := press(withResults(videos(5)), "c")
	m, _ = send(m, ytdlp.SearchResultMsg{Seq: m.searchSeq, Err: errors.New("gone")})
	if len(m.list.Items()) != 5 || len(m.back) != 0 || m.err == nil {
		t.Error("the results should stay when the channel can't be loaded")
	}
}
