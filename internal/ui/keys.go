package ui

import "github.com/charmbracelet/bubbles/key"

func bind(help, desc string, keys ...string) key.Binding {
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(help, desc))
}

var keys = struct {
	Search, Play, Audio, More, Filter, Copy, Open, Channel, Help, Back, Quit, ForceQuit key.Binding
	Watch, Pause, Rewind, Forward, Quieter, Louder, Theater, Stop                       key.Binding
	Submit, Older, Newer                                                                key.Binding
	Move, Page, Ends                                                                    key.Binding
}{
	Search:    bind("/", "search", "/"),
	Play:      bind("enter", "play", "enter"),
	Audio:     bind("a", "audio only", "a"),
	More:      bind("m", "more results", "m"),
	Filter:    bind("f", "filter", "f"),
	Copy:      bind("y", "copy link", "y"),
	Open:      bind("o", "open in browser", "o"),
	Channel:   bind("c", "channel's videos", "c"),
	Help:      bind("?", "help", "?"),
	Back:      bind("esc", "back/cancel", "esc"),
	Quit:      bind("q", "quit", "q"),
	ForceQuit: bind("ctrl+c", "quit", "ctrl+c"),

	Watch:   bind("v", "play here", "v"),
	Pause:   bind("space", "pause", " "),
	Rewind:  bind("←", "back 5s", "left"),
	Forward: bind("→", "forward 5s", "right"),
	Quieter: bind("-", "quieter", "-"),
	Louder:  bind("+", "louder", "+", "="),
	Theater: bind("t", "full size", "t"),
	Stop:    bind("s", "stop", "s"),

	Submit: bind("enter", "search", "enter"),
	Older:  bind("↑", "past searches", "up"),
	Newer:  bind("↓", "newer search", "down"),

	// Handled by the list; listed here for the help screen.
	Move: bind("↑/↓ k/j", "move", "up", "down", "k", "j"),
	Page: bind("←/→ h/l", "previous/next page", "left", "right", "h", "l"),
	Ends: bind("g/G", "first/last", "g", "G"),
}

// hints are the most useful keys right now, most important first because
// narrow terminals only have room for the first few.
func (m Model) hints() []key.Binding {
	switch {
	case m.showHelp:
		return []key.Binding{keys.Back, keys.Quit}
	case m.state == StateSearchInput:
		return []key.Binding{keys.Submit, keys.Older, keys.Back, keys.ForceQuit}
	case m.state == StateSearching:
		return []key.Binding{keys.Back, keys.Quit}
	case m.list.SettingFilter():
		return []key.Binding{bind("enter", "apply filter"), keys.Back}
	}
	if m.video != nil {
		hints := []key.Binding{keys.Pause, keys.Stop, keys.Help, keys.Quit, bind("←/→", "seek"), bind("-/+", "volume")}
		if m.split() {
			hints = append(hints, keys.Theater)
		}
		return hints
	}
	return []key.Binding{keys.Play, keys.Watch, keys.Search, keys.Help, keys.Quit, keys.Audio, keys.Channel, keys.More, keys.Filter}
}

func helpKeys() []key.Binding {
	return []key.Binding{
		keys.Play, keys.Watch, keys.Audio, keys.Copy, keys.Open, keys.Channel, keys.Search, keys.More, keys.Filter,
		keys.Move, keys.Page, keys.Ends, keys.Back, keys.Help, keys.Quit,
	}
}

func videoKeys() []key.Binding {
	return []key.Binding{
		keys.Pause, bind("←/→", "back/forward 5s"), bind("-/+", "volume"), keys.Theater, keys.Stop,
	}
}
