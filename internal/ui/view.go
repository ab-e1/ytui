package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)

	searchBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	searchBoxFocusedStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("205")).
				Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	keyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true)
)

func (m Model) View() string {
	var b strings.Builder

	// Header
	header := headerStyle.Render(" ▶ ytui ") + " " + subtitleStyle.Render("Terminal YouTube Client (Go + Bubble Tea)")
	b.WriteString(header + "\n\n")

	// Search Input Box
	var inputView string
	if m.state == StateSearchInput {
		inputView = searchBoxFocusedStyle.Render(m.textInput.View())
	} else {
		inputView = searchBoxStyle.Render(m.textInput.View())
	}
	b.WriteString(inputView + "\n\n")

	// Main Content Body
	switch m.state {
	case StateSearching:
		spin := m.spinner.View()
		b.WriteString(fmt.Sprintf(" %s Searching YouTube via yt-dlp for '%s'...\n\n", spin, m.activeQuery))

	case StateResults:
		b.WriteString(m.list.View() + "\n")

	case StateSearchInput:
		if len(m.list.Items()) > 0 {
			b.WriteString(m.list.View() + "\n")
		} else {
			welcome := lipgloss.NewStyle().
				Foreground(lipgloss.Color("248")).
				Render("  Type your search query above and press Enter to search YouTube.\n  Use mpv to stream high-quality video & audio natively.")
			b.WriteString(welcome + "\n\n")
		}
	}

	// Footer / Status & Error line
	if m.err != nil {
		b.WriteString(errorStyle.Render(" ✖ Error: "+m.err.Error()) + "\n")
	} else if m.statusMsg != "" {
		b.WriteString(statusStyle.Render(" ℹ "+m.statusMsg) + "\n")
	}

	// Keybind hints footer
	keyHints := fmt.Sprintf(
		" %s %s   %s %s   %s %s   %s %s",
		keyStyle.Render("/"), helpStyle.Render("search"),
		keyStyle.Render("enter"), helpStyle.Render("play"),
		keyStyle.Render("esc"), helpStyle.Render("back/cancel"),
		keyStyle.Render("q"), helpStyle.Render("quit"),
	)
	b.WriteString(keyHints)

	return b.String()
}
