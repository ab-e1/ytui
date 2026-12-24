package ui

import (
	"context"
	"fmt"
	"image"
	"slices"
	"strings"
	"ytui/internal/model"
	"ytui/internal/thumb"
	"ytui/internal/ytdlp"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// ThumbMsg delivers a downloaded thumbnail.
type ThumbMsg struct {
	VideoID string
	Image   *image.RGBA
	Err     error
}

// noticeMsg reports the outcome of a background action in the status line.
type noticeMsg struct {
	text string
	err  error
}

func (m *Model) fetchThumbnails(videos []model.Video) tea.Cmd {
	if m.thumbCols == 0 {
		return nil
	}
	ctx := m.thumbCtx
	var cmds []tea.Cmd
	sem := make(chan struct{}, 4)

	for _, v := range videos {
		cmds = append(cmds, func() tea.Msg {
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return ThumbMsg{VideoID: v.ID, Err: ctx.Err()}
			}
			img, err := thumb.Fetch(ctx, v.ID, v.ThumbnailURL)
			return ThumbMsg{VideoID: v.ID, Image: img, Err: err}
		})
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	return m, tea.Batch(cmd, m.updatePreview())
}

func (m *Model) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case ytdlp.SearchResultMsg:
		return m.handleResults(msg)

	case ThumbMsg:
		if msg.Err == nil {
			m.images[msg.VideoID] = msg.Image
		}
		return nil

	case previewRestedMsg:
		return m.sharpenPreview(msg)

	case sharpThumbMsg:
		m.sharp.add(msg.VideoID, msg.Image)
		return nil

	case uploadedMsg:
		if msg.err == nil && msg.seq == m.preview.seq {
			m.preview.lines = msg.lines
		}
		return nil

	case ytdlp.PlayFinishedMsg:
		// Terminals drop uploaded images when leaving the alternate screen, as
		// happens during playback, so the preview has to be made again.
		m.resetPreview()
		if msg.Err != nil {
			m.err = msg.Err
			return nil
		}
		m.setStatus("Finished playback")
		m.noteHistory(m.history.MarkWatched(msg.Video.ID))
		return nil

	case videoMsg:
		return m.handleVideo(msg)

	case noticeMsg:
		m.setStatus(msg.text)
		m.err = msg.err
		return nil

	case spinner.TickMsg:
		if m.state != StateSearching && !m.loadingMore && !m.videoLoading() {
			return nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return cmd

	case list.FilterMatchesMsg:
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		if m.keepID != "" {
			m.selectVideo(m.keepID)
			m.keepID = ""
		}
		return cmd
	}

	// Anything else is internal to the components, such as cursor blinking.
	var inputCmd, listCmd tea.Cmd
	m.textInput, inputCmd = m.textInput.Update(msg)
	m.list, listCmd = m.list.Update(msg)
	return tea.Batch(inputCmd, listCmd)
}

func (m *Model) handleKey(msg tea.KeyMsg) tea.Cmd {
	if key.Matches(msg, keys.ForceQuit) {
		return m.quit()
	}

	// While text is being typed, letters are text and not commands.
	if m.state == StateSearchInput {
		return m.handleInputKey(msg)
	}
	if m.state == StateResults && m.list.SettingFilter() {
		m.keepID = ""
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return cmd
	}

	if key.Matches(msg, keys.Quit) {
		return m.quit()
	}
	if m.showHelp {
		if key.Matches(msg, keys.Help, keys.Back) {
			m.showHelp = false
		}
		return nil
	}
	if m.state == StateSearching {
		if key.Matches(msg, keys.Back) {
			m.stopSearch()
			m.setStatus("Search cancelled")
			return m.leaveSearch()
		}
		return nil
	}
	if m.video != nil {
		if cmd, handled := m.handleVideoKey(msg); handled {
			return cmd
		}
	}
	return m.handleResultsKey(msg)
}

func (m *Model) handleInputKey(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, keys.Submit):
		if query := strings.TrimSpace(m.textInput.Value()); query != "" {
			return m.startSearch(query, quoted(query))
		}
		return nil
	case key.Matches(msg, keys.Back):
		if len(m.list.Items()) > 0 {
			return m.leaveSearch()
		}
		return nil
	case key.Matches(msg, keys.Older):
		m.recallSearch(m.recall + 1)
		return nil
	case key.Matches(msg, keys.Newer):
		m.recallSearch(m.recall - 1)
		return nil
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return cmd
}

func (m *Model) handleResultsKey(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, keys.Search):
		return m.focusSearch()
	case key.Matches(msg, keys.Help):
		m.showHelp = true
		return nil
	case key.Matches(msg, keys.More):
		return m.loadMore()
	case key.Matches(msg, keys.Back):
		// Undo one thing at a time: loading, then the filter, then leave.
		if m.loadingMore {
			m.stopSearch()
			m.setStatus("Cancelled loading more results")
			return nil
		}
		if !m.list.IsFiltered() {
			if len(m.back) > 0 {
				return m.goBack()
			}
			return m.focusSearch()
		}
	}

	if video, ok := m.list.SelectedItem().(model.Video); ok {
		switch {
		case key.Matches(msg, keys.Play):
			return m.play(video, false)
		case key.Matches(msg, keys.Watch):
			return m.playHere(video)
		case key.Matches(msg, keys.Audio):
			return m.play(video, true)
		case key.Matches(msg, keys.Channel):
			return m.browseChannel(video)
		case key.Matches(msg, keys.Copy):
			copyText := m.copyText
			return func() tea.Msg {
				viaTerminal, err := copyText(video.URL)
				if viaTerminal {
					return noticeMsg{"Asked the terminal to copy " + video.URL, err}
				}
				return noticeMsg{"Copied " + video.URL, err}
			}
		case key.Matches(msg, keys.Open):
			openURL := m.openURL
			return func() tea.Msg {
				return noticeMsg{"Opened in browser: " + video.Title, openURL(video.URL)}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *Model) startSearch(query, label string) tea.Cmd {
	m.state = StateSearching
	m.activeQuery = query
	m.activeLabel = label
	m.browsing = false
	m.recall = 0
	m.textInput.Blur()
	m.setStatus("")
	return m.runSearch(query, m.limit)
}

func (m *Model) browseChannel(video model.Video) tea.Cmd {
	if video.ChannelURL == "" {
		m.setStatus("No channel link for this video")
		return nil
	}
	cmd := m.startSearch(strings.TrimSuffix(video.ChannelURL, "/")+"/videos", video.Channel)
	m.browsing = true
	return cmd
}

// goBack returns from a channel to the results it was opened from.
func (m *Model) goBack() tea.Cmd {
	last := len(m.back) - 1
	previous := m.back[last]
	m.back = m.back[:last]

	m.list.ResetFilter()
	m.list.SetItems(previous.items)
	m.list.Select(previous.index)
	previous.items = nil
	m.results = previous
	m.layout()
	m.setStatus("Back to " + previous.label)

	var missing []model.Video
	for _, item := range m.list.Items() {
		if v := item.(model.Video); m.images[v.ID] == nil {
			missing = append(missing, v)
		}
	}
	return m.fetchThumbnails(missing)
}

// loadMore repeats the search with a higher limit, because yt-dlp can't
// continue a previous one. Known videos are skipped when results arrive.
func (m *Model) loadMore() tea.Cmd {
	if m.loadingMore || m.results.query == "" {
		return nil
	}
	cmd := m.runSearch(m.results.query, m.results.requested+m.limit)
	m.loadingMore = true
	m.setStatus("Loading more results...")
	return cmd
}

func (m *Model) runSearch(query string, limit int) tea.Cmd {
	m.stopSearch()
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelSearch = cancel
	return tea.Batch(m.spinner.Tick, ytdlp.SearchCmd(ctx, m.searchSeq, query, limit))
}

// stopSearch cancels the search in flight, if any, and disowns its reply.
func (m *Model) stopSearch() {
	if m.cancelSearch != nil {
		m.cancelSearch()
		m.cancelSearch = nil
	}
	m.searchSeq++
	m.loadingMore = false
}

func (m *Model) handleResults(msg ytdlp.SearchResultMsg) tea.Cmd {
	if msg.Seq != m.searchSeq {
		return nil
	}
	more := m.loadingMore
	m.stopSearch()

	if msg.Err != nil {
		m.setStatus("")
		m.err = msg.Err
		if more {
			return nil
		}
		return m.leaveSearch()
	}
	if more {
		return m.appendResults(msg.Videos)
	}

	if m.cancelThumbs != nil {
		m.cancelThumbs()
	}
	m.thumbCtx, m.cancelThumbs = context.WithCancel(context.Background())

	if m.browsing {
		m.results.items = m.list.Items()
		m.results.index = m.list.GlobalIndex()
		m.back = append(m.back, m.results)
	} else {
		m.back = nil
		m.images = make(map[string]*image.RGBA)
	}
	m.results = results{query: msg.Query, label: m.activeLabel, title: "YouTube Search Results", requested: m.limit}
	if m.browsing {
		m.results.title = "Videos from " + m.activeLabel
	}
	m.keepID = ""
	m.list.ResetFilter()
	m.layout()
	m.list.SetItems(toItems(msg.Videos))
	m.list.ResetSelected()
	m.setStatus(fmt.Sprintf("Found %s for %s", countResults(len(msg.Videos)), m.results.label))
	if !m.browsing {
		m.noteHistory(m.history.AddSearch(msg.Query))
	}
	return tea.Batch(m.leaveSearch(), m.fetchThumbnails(msg.Videos))
}

func (m *Model) appendResults(videos []model.Video) tea.Cmd {
	m.results.requested += m.limit

	items := m.list.Items()
	known := make(map[string]bool, len(items))
	for _, item := range items {
		known[item.(model.Video).ID] = true
	}
	videos = slices.DeleteFunc(videos, func(v model.Video) bool { return known[v.ID] })
	if len(videos) == 0 {
		m.setStatus("No more results")
		return nil
	}

	if selected, ok := m.list.SelectedItem().(model.Video); ok && m.list.FilterState() != list.Unfiltered {
		m.keepID = selected.ID
	}
	filterCmd := m.list.SetItems(slices.Concat(items, toItems(videos)))
	m.setStatus(fmt.Sprintf("Added %s", countResults(len(videos))))
	return tea.Batch(filterCmd, m.fetchThumbnails(videos))
}

func (m *Model) play(video model.Video, audioOnly bool) tea.Cmd {
	m.stopVideo()
	m.setStatus(fmt.Sprintf("Playing '%s' in %s...", video.Title, ytdlp.PlayerName(m.player)))
	return ytdlp.PlayVideoCmd(m.player, video, audioOnly)
}

// leaveSearch returns to the results, or to the search box if there are none.
func (m *Model) leaveSearch() tea.Cmd {
	if len(m.list.Items()) == 0 {
		return m.focusSearch()
	}
	m.state = StateResults
	m.textInput.Blur()
	return nil
}

func (m *Model) focusSearch() tea.Cmd {
	m.state = StateSearchInput
	m.recall = 0
	return m.textInput.Focus()
}

// recallSearch shows the n-th most recent search; 0 is the unsent draft.
func (m *Model) recallSearch(n int) {
	past := m.history.Searches()
	if n < 0 || n > len(past) {
		return
	}
	if m.recall == 0 {
		m.draft = m.textInput.Value()
	}
	m.recall = n
	if n == 0 {
		m.textInput.SetValue(m.draft)
	} else {
		m.textInput.SetValue(past[len(past)-n])
	}
	m.textInput.CursorEnd()
}

func (m *Model) selectVideo(id string) {
	for i, item := range m.list.VisibleItems() {
		if item.(model.Video).ID == id {
			m.list.Select(i)
			return
		}
	}
}

func (m *Model) quit() tea.Cmd {
	m.stopSearch()
	if m.cancelThumbs != nil {
		m.cancelThumbs()
	}
	return tea.Quit
}

func (m *Model) setStatus(s string) {
	m.statusMsg = s
	m.err = nil
}

// noteHistory mentions a history problem without treating it as a failure.
func (m *Model) noteHistory(err error) {
	if err != nil {
		m.statusMsg += fmt.Sprintf(" (history not saved: %v)", err)
	}
}

func quoted(query string) string { return "'" + query + "'" }

func toItems(videos []model.Video) []list.Item {
	items := make([]list.Item, len(videos))
	for i, v := range videos {
		items[i] = v
	}
	return items
}

func countResults(n int) string {
	if n == 1 {
		return "1 result"
	}
	return fmt.Sprintf("%d results", n)
}
