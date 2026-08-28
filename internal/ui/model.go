package ui

import (
	"context"
	"fmt"
	"io"
	"strings"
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

type ThumbPreset struct {
	Name string
	Cols int
	Rows int
}

func GetThumbPreset(name string) ThumbPreset {
	switch strings.ToLower(name) {
	case "small", "s":
		return ThumbPreset{Name: "small", Cols: 7, Rows: 2}
	case "large", "l":
		return ThumbPreset{Name: "large", Cols: 16, Rows: 4}
	default:
		return ThumbPreset{Name: "medium", Cols: 12, Rows: 3}
	}
}

type Model struct {
	state        SessionState
	textInput    textinput.Model
	list         list.Model
	spinner      spinner.Model
	searchLimit  int
	playerBinary string
	thumbPreset  ThumbPreset

	activeQuery  string
	searchSeq    uint64
	thumbCache   map[string][]string
	cancelSearch context.CancelFunc
	statusMsg    string
	err          error
	width        int
	height       int
}

type itemDelegate struct {
	cache     map[string][]string
	preset    ThumbPreset
	termWidth int
}

func (d itemDelegate) Height() int                               { return d.preset.Rows }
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
	urlStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("238"))

	isIndexSelected := index == m.Index()

	artLines := make([]string, d.preset.Rows)
	if d.termWidth >= 60 {
		if cachedArt, found := d.cache[v.ID]; found && len(cachedArt) == d.preset.Rows {
			for i := 0; i < d.preset.Rows; i++ {
				artLines[i] = cachedArt[i] + " "
			}
		} else {
			placeholder := strings.Repeat("░", d.preset.Cols) + " "
			dimmed := lipgloss.NewStyle().Foreground(lipgloss.Color("236")).Render(placeholder)
			for i := 0; i < d.preset.Rows; i++ {
				artLines[i] = dimmed
			}
		}
	} else {
		for i := 0; i < d.preset.Rows; i++ {
			artLines[i] = ""
		}
	}

	var title, meta, extra string
	if isIndexSelected {
		title = selectedTitleStyle.Render("▶ " + v.Title)
		meta = selectedMetaStyle.Render(fmt.Sprintf("   %s • %s", v.Channel, v.Duration))
		extra = selectedMetaStyle.Render(fmt.Sprintf("   ID: %s", v.ID))
	} else {
		title = titleStyle.Render("  " + v.Title)
		meta = metaStyle.Render(fmt.Sprintf("   %s • %s", v.Channel, v.Duration))
		extra = urlStyle.Render(fmt.Sprintf("   ID: %s", v.ID))
	}

	for i := 0; i < d.preset.Rows; i++ {
		var text string
		switch i {
		case 0:
			text = title
		case 1:
			text = meta
		case 2:
			text = extra
		default:
			text = ""
		}

		if i == d.preset.Rows-1 {
			fmt.Fprintf(w, "%s%s", artLines[i], text)
		} else {
			fmt.Fprintf(w, "%s%s\n", artLines[i], text)
		}
	}
}

func NewModel(initialQuery string, limit int, player string, thumbSize string) Model {
	preset := GetThumbPreset(thumbSize)

	ti := textinput.New()
	ti.Placeholder = "Search YouTube..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	cache := make(map[string][]string)
	delegate := itemDelegate{cache: cache, preset: preset, termWidth: 80}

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
		thumbPreset:  preset,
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
