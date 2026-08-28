package ui

import (
	"context"
	"fmt"
	"ytui/internal/model"
	"ytui/internal/thumb"
	"ytui/internal/ytdlp"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type ThumbMsg struct {
	SearchSeq uint64
	VideoID   string
	Art       []string
	Err       error
}

func getThumbRows(termHeight int) int {
	rows := termHeight - 14
	if rows < 5 {
		return 5
	}
	if rows > 10 {
		return 10
	}
	return rows
}

func fetchThumbnailsBatchCmd(ctx context.Context, searchSeq uint64, videos []model.Video, cols, rows int) tea.Cmd {
	var cmds []tea.Cmd
	sem := make(chan struct{}, 4)

	for _, v := range videos {
		vID := v.ID
		thumbURL := v.ThumbnailURL

		cmds = append(cmds, func() tea.Msg {
			sem <- struct{}{}
			defer func() { <-sem }()

			art, err := thumb.FetchAndRender(ctx, vID, thumbURL, cols, rows)
			return ThumbMsg{
				SearchSeq: searchSeq,
				VideoID:   vID,
				Art:       art,
				Err:       err,
			}
		})
	}

	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Split screen adjustments
		if msg.Width >= 90 {
			leftWidth := (msg.Width * 55) / 100
			m.list.SetSize(leftWidth, msg.Height-6)
		} else {
			m.list.SetSize(msg.Width, msg.Height-6)
		}

		m.textInput.Width = msg.Width - 10
		if m.textInput.Width < 20 {
			m.textInput.Width = 20
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			if m.cancelSearch != nil {
				m.cancelSearch()
			}
			return m, tea.Quit
		}

		switch m.state {
		case StateSearchInput:
			switch msg.Type {
			case tea.KeyEnter:
				query := m.textInput.Value()
				if query != "" {
					if m.cancelSearch != nil {
						m.cancelSearch()
					}
					ctx, cancel := context.WithCancel(context.Background())
					m.cancelSearch = cancel
					m.activeQuery = query
					m.state = StateSearching
					m.err = nil
					m.statusMsg = fmt.Sprintf("Searching for '%s'...", query)

					return m, tea.Batch(m.spinner.Tick, ytdlp.SearchCmd(ctx, query, m.searchLimit))
				}
			case tea.KeyEsc:
				if len(m.list.Items()) > 0 {
					m.state = StateResults
					m.textInput.Blur()
					return m, nil
				}
			}

			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd

		case StateSearching:
			if key.Matches(msg, keys.Back) {
				if m.cancelSearch != nil {
					m.cancelSearch()
					m.cancelSearch = nil
				}
				m.statusMsg = "Search cancelled"
				if len(m.list.Items()) > 0 {
					m.state = StateResults
				} else {
					m.state = StateSearchInput
					m.textInput.Focus()
				}
				return m, nil
			}

		case StateResults:
			if m.list.FilterState() == list.Filtering {
				var cmd tea.Cmd
				m.list, cmd = m.list.Update(msg)
				return m, cmd
			}

			switch {
			case key.Matches(msg, keys.Search):
				m.state = StateSearchInput
				m.textInput.Focus()
				return m, nil

			case key.Matches(msg, keys.Back):
				m.state = StateSearchInput
				m.textInput.Focus()
				return m, nil

			case key.Matches(msg, keys.Play):
				selectedItem := m.list.SelectedItem()
				if selectedItem != nil {
					if video, ok := selectedItem.(model.Video); ok {
						m.statusMsg = fmt.Sprintf("Playing '%s' in mpv...", video.Title)
						return m, ytdlp.PlayVideoCmd(m.playerBinary, video.URL)
					}
				}
			}

			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}

	case ytdlp.SearchResultMsg:
		m.cancelSearch = nil
		if msg.Err != nil {
			m.err = msg.Err
			m.statusMsg = fmt.Sprintf("Search error: %v", msg.Err)
			if len(m.list.Items()) > 0 {
				m.state = StateResults
			} else {
				m.state = StateSearchInput
				m.textInput.Focus()
			}
			return m, nil
		}

		m.searchSeq++
		m.thumbCache = make(map[string][]string)

		items := make([]list.Item, len(msg.Videos))
		for i, v := range msg.Videos {
			items[i] = v
		}

		m.list.SetItems(items)
		m.list.ResetSelected()
		m.state = StateResults
		m.err = nil
		m.textInput.Blur()
		m.statusMsg = fmt.Sprintf("Found %d results for '%s'", len(msg.Videos), msg.Query)

		thumbRows := getThumbRows(m.height)
		thumbCmd := fetchThumbnailsBatchCmd(context.Background(), m.searchSeq, msg.Videos, 32, thumbRows)
		return m, thumbCmd

	case ThumbMsg:
		if msg.SearchSeq != m.searchSeq {
			return m, nil
		}
		if msg.Err == nil {
			m.thumbCache[msg.VideoID] = msg.Art
		}
		return m, nil

	case ytdlp.PlayFinishedMsg:
		if msg.Err != nil {
			m.err = msg.Err
			m.statusMsg = fmt.Sprintf("Playback stopped with error: %v", msg.Err)
		} else {
			m.err = nil
			m.statusMsg = "Finished playback"
		}
		return m, nil

	case spinner.TickMsg:
		if m.state == StateSearching {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}
