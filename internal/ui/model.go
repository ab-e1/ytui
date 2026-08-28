package ui

import (
	"context"
	"fmt"
	"io"
	"ytui/internal/model"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SessionState int

const (
	StateSearchInput SessionState = iota
	StateSearching
	StateResults
)

type Model struct {
	state        SessionState
	textInput    textinput.Model
	list         list.Model
	spinner      spinner.Model
	searchLimit  int
	playerBinary string

	activeQuery  string
	searchSeq    uint64
	thumbCache   map[string][2]string
	cancelSearch context.CancelFunc
	statusMsg    string
	err          error
	width        int
	height       int
}

type itemDelegate struct {
	cache     map[string][2]string
	termWidth int
}

func (d itemDelegate) Height() int                               { return 2 }
func (d itemDelegate) Spacing() int                              { return 0 }
func (d itemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	v, ok := listItem.(model.Video)
	if !ok {
		return
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	selectedTitleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	selectedMetaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("213"))

	isIndexSelected := index == m.Index()

	var artTop, artBot string
	// If terminal width >= 60, render inline 7-col thumbnail or 7-col alignment placeholder
	if d.termWidth >= 60 {
		if art, found := d.cache[v.ID]; found {
			artTop = art[0] + " "
			artBot = art[1] + " "
		} else {
			placeholder := "░░░░░░░ "
			dimmedPlaceholder := lipgloss.NewStyle().Foreground(lipgloss.Color("236")).Render(placeholder)
			artTop = dimmedPlaceholder
			artBot = dimmedPlaceholder
		}
	}

	var title, meta string
	if isIndexSelected {
		title = selectedTitleStyle.Render("▶ " + v.Title)
		meta = selectedMetaStyle.Render(fmt.Sprintf("   %s • %s", v.Channel, v.Duration))
	} else {
		title = titleStyle.Render("  " + v.Title)
		meta = metaStyle.Render(fmt.Sprintf("   %s • %s", v.Channel, v.Duration))
	}

	fmt.Fprintf(w, "%s%s\n%s%s", artTop, title, artBot, meta)
}

func NewModel(initialQuery string, limit int, player string) Model {
	ti := textinput.New()
	ti.Placeholder = "Search YouTube..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	cache := make(map[string][2]string)
	delegate := itemDelegate{cache: cache, termWidth: 80}

	l := list.New([]list.Item{}, delegate, 80, 20)
	l.Title = "YouTube Search Results"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("62")).Foreground(lipgloss.Color("230")).Padding(0, 1)

	state := StateSearchInput
	if initialQuery != "" {
		state = StateSearching
	}

	return Model{
		state:        state,
		textInput:    ti,
		list:         l,
		spinner:      s,
		searchLimit:  limit,
		playerBinary: player,
		activeQuery:  initialQuery,
		thumbCache:   cache,
	}
}

func (m Model) Init() tea.Cmd {
	if m.activeQuery != "" {
		return tea.Batch(m.spinner.Tick, textinput.Blink)
	}
	return textinput.Blink
}
