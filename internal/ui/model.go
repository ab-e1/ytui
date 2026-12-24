package ui

import (
	"context"
	"image"
	"ytui/internal/desktop"
	"ytui/internal/history"
	"ytui/internal/thumb"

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

// Options configures a new Model.
type Options struct {
	Query     string         // searched on startup if not empty
	Limit     int            // results per search, and per "more"
	Player    string         // media player binary
	ThumbCols int            // widest thumbnail in columns, 0 for none
	Kitty     *thumb.Kitty   // shows real images if the terminal can, or nil
	History   *history.Store // nil keeps history in memory
	Notice    string         // shown in the status line on startup
}

type Model struct {
	state     SessionState
	showHelp  bool
	textInput textinput.Model
	list      list.Model
	spinner   spinner.Model
	initCmd   tea.Cmd

	limit     int
	player    string
	history   *history.Store
	thumbCols int
	kitty     *thumb.Kitty
	copyText  func(string) (bool, error)
	openURL   func(string) error

	// The search in flight. Replies whose sequence number isn't searchSeq
	// belong to a cancelled search and are ignored.
	searchSeq    uint64
	activeQuery  string
	activeLabel  string // describes the search, such as "'cats'"
	browsing     bool   // the search lists a channel
	cancelSearch context.CancelFunc
	loadingMore  bool

	results results
	back    []results // earlier results to return to from a channel
	keepID  string    // video to reselect once the filter has been re-applied

	recall int    // position while browsing past searches, 0 for the draft
	draft  string // what was typed before browsing them

	images       map[string]*image.RGBA // quick thumbnails, for every result
	sharp        sharpCache             // detailed ones, for recent selections
	thumbCtx     context.Context
	cancelThumbs context.CancelFunc
	preview      preview

	video   *videoPane // playing inside ytui, or nil
	theater bool       // the video takes the whole width

	statusMsg string
	err       error
	width     int
	height    int
}

// results describes what the list shows. The items and position are only
// filled in while the results are waiting in Model.back.
type results struct {
	query     string
	label     string
	title     string
	requested int // how many videos have been asked for

	items []list.Item
	index int
}

func NewModel(opts Options) Model {
	ti := textinput.New()
	ti.Placeholder = "Search YouTube..."
	ti.CharLimit = 156
	ti.Focus()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	if opts.History == nil {
		opts.History, _ = history.Open("")
	}

	l := list.New(nil, itemDelegate{history: opts.History}, 0, 0)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()
	l.KeyMap.Filter = keys.Filter
	l.KeyMap.NextPage.SetKeys("right", "l", "pgdown", "d") // without "f", which filters
	l.Styles.Title = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("62")).Foreground(lipgloss.Color("230")).Padding(0, 1)

	m := Model{
		textInput: ti,
		list:      l,
		spinner:   s,
		limit:     opts.Limit,
		player:    opts.Player,
		history:   opts.History,
		thumbCols: opts.ThumbCols,
		kitty:     opts.Kitty,
		copyText:  desktop.Copy,
		openURL:   desktop.OpenURL,
		images:    make(map[string]*image.RGBA),
		statusMsg: opts.Notice,
		width:     80,
		height:    24,
	}
	m.initCmd = textinput.Blink
	if opts.Query != "" {
		m.textInput.SetValue(opts.Query)
		m.initCmd = m.startSearch(opts.Query, quoted(opts.Query))
	}
	m.layout()
	return m
}

func (m Model) Init() tea.Cmd {
	return m.initCmd
}
