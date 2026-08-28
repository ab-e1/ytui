package ui

import (
	"fmt"
	"strings"
	"ytui/internal/model"
	"ytui/internal/thumb"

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

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(1, 2)

	cardTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	cardMetaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246"))

	cardActionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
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

	// Clear all Kitty graphics images at the start of every frame
	// This prevents stale thumbnails from lingering during search, resize, or navigation
	if thumb.DetectGraphicsProtocol() == thumb.ProtocolKitty {
		b.WriteString("\x1b_Ga=d,d=a\x1b\\")
	}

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
		if m.width >= 90 {
			leftWidth := (m.width * 52) / 100
			rightWidth := m.width - leftWidth - 4
			if rightWidth < 36 {
				rightWidth = 36
			}

			m.list.SetSize(leftWidth, m.height-6)
			leftView := m.list.View()

			rightView := renderPreviewCard(m, rightWidth)

			mainView := lipgloss.JoinHorizontal(lipgloss.Top, leftView, "  ", rightView)
			b.WriteString(mainView + "\n")
		} else {
			m.list.SetSize(m.width, m.height-6)
			b.WriteString(m.list.View() + "\n")
		}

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

func renderPreviewCard(m Model, cardWidth int) string {
	selected := m.list.SelectedItem()
	if selected == nil {
		return cardStyle.Width(cardWidth).Render("No video selected")
	}

	video, ok := selected.(model.Video)
	if !ok {
		return cardStyle.Width(cardWidth).Render("No video selected")
	}

	var cardContent strings.Builder

	cols := 32
	rows := getThumbRows(m.height)

	if art, found := m.thumbCache[video.ID]; found && len(art) >= rows {
		for i := 0; i < rows; i++ {
			cardContent.WriteString(art[i] + "\n")
		}
	} else {
		placeholderLine := lipgloss.NewStyle().Foreground(lipgloss.Color("236")).Render(strings.Repeat("░", cols))
		for i := 0; i < rows; i++ {
			cardContent.WriteString(placeholderLine + "\n")
		}
	}

	cardContent.WriteString("\n")
	cardContent.WriteString(cardTitleStyle.Render(video.Title) + "\n\n")
	cardContent.WriteString(cardMetaStyle.Render("Channel:  ") + video.Channel + "\n")
	cardContent.WriteString(cardMetaStyle.Render("Duration: ") + video.Duration + "\n")
	cardContent.WriteString(cardMetaStyle.Render("Video ID: ") + video.ID + "\n\n")
	cardContent.WriteString(cardActionStyle.Render("▶ Press ENTER to play in mpv"))

	cardHeight := m.height - 6
	if cardHeight < 14 {
		cardHeight = 14
	}

	return cardStyle.Width(cardWidth).Height(cardHeight).Render(cardContent.String())
}
