package ui

import (
	"fmt"
	"io"
	"strings"
	"time"
	"ytui/internal/history"
	"ytui/internal/model"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	itemTitleStyle         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	itemSelectedTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	itemMetaStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	itemSelectedMetaStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("213"))
	watchedStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	liveStyle              = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
)

type itemDelegate struct{ history *history.Store }

func (d itemDelegate) Height() int                         { return 2 }
func (d itemDelegate) Spacing() int                        { return 0 }
func (d itemDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	v, ok := listItem.(model.Video)
	if !ok {
		return
	}

	cursor, titleStyle, metaStyle := "  ", itemTitleStyle, itemMetaStyle
	if index == m.Index() {
		cursor, titleStyle, metaStyle = "▶ ", itemSelectedTitleStyle, itemSelectedMetaStyle
	}
	watched := ""
	if d.history.Watched(v.ID) {
		watched = watchedStyle.Render("✓ ")
	}

	// The badge goes first so that truncation can't hide it.
	badge := ""
	if v.Live {
		badge = liveStyle.Render("LIVE") + metaStyle.Render(" • ")
	}
	parts := []string{v.Channel}
	if length := lengthText(v); length != "" && !v.Live {
		parts = append(parts, length)
	}
	if views := viewsText(v); views != "" {
		parts = append(parts, views)
	}
	if age := model.FormatAge(v.Uploaded, time.Now()); age != "" {
		parts = append(parts, age)
	}

	title := titleStyle.Render(cursor) + watched + titleStyle.Render(v.Title)
	meta := "   " + badge + metaStyle.Render(strings.Join(parts, " • "))
	fmt.Fprintf(w, "%s\n%s", ansi.Truncate(title, m.Width(), "…"), ansi.Truncate(meta, m.Width(), "…"))
}

func lengthText(v model.Video) string {
	switch {
	case v.Live:
		return "LIVE"
	case v.Upcoming:
		return "Upcoming"
	}
	return v.Duration
}

func viewsText(v model.Video) string {
	switch {
	case v.Watching > 0 && v.Upcoming:
		return model.FormatCount(v.Watching) + " waiting"
	case v.Watching > 0:
		return model.FormatCount(v.Watching) + " watching"
	case v.Views == 1:
		return "1 view"
	case v.Views > 0:
		return model.FormatCount(v.Views) + " views"
	}
	return ""
}
