package ui

import (
	"fmt"
	"strings"
	"time"
	"ytui/internal/model"
	"ytui/internal/thumb"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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
			Padding(0, 2)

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

const (
	splitWidth  = 90 // narrower terminals show no preview card
	roomyHeight = 30 // shorter terminals drop the blank lines
	tinyHeight  = 12 // even shorter ones drop the header too
	columnGap   = 2
)

func (m Model) roomy() bool     { return m.height >= roomyHeight }
func (m Model) split() bool     { return m.width >= splitWidth }
func (m Model) cardWidth() int  { return m.width - m.list.Width() - columnGap }
func (m Model) cardInner() int  { return m.cardWidth() - cardStyle.GetHorizontalFrameSize() }
func (m Model) cardHeight() int { return m.bodyHeight() - cardStyle.GetVerticalFrameSize() }

// bodyHeight is what remains for the main area after the header, search box
// (3 lines), status line and key hints.
func (m Model) bodyHeight() int {
	h := m.height - 5
	if m.height >= tinyHeight {
		h--
	}
	if m.roomy() {
		h -= 2
	}
	return max(h, 1)
}

// layout sizes the components to the window.
func (m *Model) layout() {
	listWidth := m.width
	if m.split() {
		listWidth = m.width * 52 / 100
	}
	m.list.SetSize(listWidth, m.bodyHeight())

	// One extra column is for the cursor after the last character.
	frame := searchBoxStyle.GetHorizontalFrameSize() + lipgloss.Width(m.textInput.Prompt) + 1
	m.textInput.Width = max(m.width-frame, 1)
}

func (m Model) View() string {
	gap := ""
	if m.roomy() {
		gap = "\n"
	}

	var b strings.Builder
	if m.height >= tinyHeight {
		b.WriteString(headerStyle.Render(" ▶ ytui ") + " " + subtitleStyle.Render("Terminal YouTube Client (Go + Bubble Tea)") + "\n" + gap)
	}

	box := searchBoxStyle
	if m.state == StateSearchInput {
		box = searchBoxFocusedStyle
	}
	b.WriteString(box.Render(m.textInput.View()) + "\n" + gap)

	// Pad the body so the footer stays at the bottom of the window.
	body := fit(m.bodyView(), m.width, m.bodyHeight())
	b.WriteString(lipgloss.NewStyle().Height(m.bodyHeight()).Render(body) + "\n")

	b.WriteString(m.statusView() + "\n")

	b.WriteString(m.hintsView())

	return fit(b.String(), m.width, m.height)
}

func (m Model) bodyView() string {
	switch {
	case m.showHelp:
		return helpView()
	case m.state == StateSearching:
		return fmt.Sprintf(" %s Searching YouTube via yt-dlp for '%s'...", m.spinner.View(), m.activeQuery)
	case len(m.list.Items()) == 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("248")).
			Render("  Type your search query above and press Enter to search YouTube.\n  Videos play in mpv, or the player chosen with -m.")
	case m.split():
		return lipgloss.JoinHorizontal(lipgloss.Top, m.list.View(), strings.Repeat(" ", columnGap), m.cardView())
	}
	return m.list.View()
}

// hintsView shows as many whole key hints as fit on one line.
func (m Model) hintsView() string {
	line := ""
	for _, k := range m.hints() {
		hint := "   " + keyStyle.Render(k.Help().Key) + " " + helpStyle.Render(k.Help().Desc)
		if line == "" {
			hint = hint[2:]
		}
		if lipgloss.Width(line+hint) > m.width {
			break
		}
		line += hint
	}
	return line
}

func (m Model) statusView() string {
	switch {
	case m.err != nil:
		return errorStyle.Render(" " + oneLine("✖ Error: "+m.err.Error(), m.width-1))
	case m.loadingMore:
		return " " + m.spinner.View() + statusStyle.Render(m.statusMsg)
	case m.statusMsg != "":
		return statusStyle.Render(" " + oneLine("ℹ "+m.statusMsg, m.width-1))
	}
	return ""
}

func helpView() string {
	lines := []string{cardTitleStyle.Render("  Keys")}
	for _, k := range helpKeys() {
		lines = append(lines, fmt.Sprintf("  %s %s", keyStyle.Width(9).Render(k.Help().Key), k.Help().Desc))
	}
	return strings.Join(lines, "\n")
}

func (m Model) cardView() string {
	card := cardStyle.Width(m.cardWidth() - cardStyle.GetHorizontalBorderSize())
	video, ok := m.list.SelectedItem().(model.Video)
	if !ok {
		return card.Render("No video selected")
	}

	lines := m.cardText(video)
	if size := m.previewSize(video); size.Rows > 0 {
		art := m.preview.lines
		if m.preview.id != video.ID || m.preview.size != size {
			row := lipgloss.NewStyle().Foreground(lipgloss.Color("236")).Render(strings.Repeat("░", size.Cols))
			art = strings.Split(strings.Repeat(row+"\n", size.Rows-1)+row, "\n")
		}
		if m.roomy() {
			art = append(art[:len(art):len(art)], "")
		}
		lines = append(art[:len(art):len(art)], lines...)
	}
	return card.Render(fit(strings.Join(lines, "\n"), m.cardInner(), m.cardHeight()))
}

// cardText is the part of the card below the thumbnail.
func (m Model) cardText(video model.Video) []string {
	inner := max(m.cardInner(), 1)
	var gap []string
	if m.roomy() {
		gap = []string{""}
	}

	title := strings.Split(ansi.Wrap(video.Title, inner, ""), "\n")
	if len(title) > 2 {
		title = []string{title[0], ansi.Truncate(title[1]+" "+title[2], inner-1, "") + "…"}
	}
	var lines []string
	for _, line := range title {
		lines = append(lines, cardTitleStyle.Render(line))
	}
	lines = append(lines, gap...)

	field := func(label, value string) {
		if value != "" {
			lines = append(lines, ansi.Truncate(cardMetaStyle.Render(fmt.Sprintf("%-10s", label))+value, inner, "…"))
		}
	}
	field("Channel:", video.Channel)
	field("Duration:", lengthText(video))
	field("Views:", viewsText(video))
	field("Uploaded:", model.FormatAge(video.Uploaded, time.Now()))
	if m.roomy() {
		field("Video ID:", video.ID)
	}
	lines = append(lines, gap...)
	return append(lines, cardActionStyle.Render("▶ Press ENTER to play"))
}

// previewSize picks the largest allowed thumbnail that fits next to the text,
// or a zero Size if none does.
func (m Model) previewSize(video model.Video) thumb.Size {
	rows := m.cardHeight() - len(m.cardText(video))
	if m.roomy() {
		rows--
	}
	for _, size := range m.thumbSizes {
		if size.Cols <= m.cardInner() && size.Rows <= rows {
			return size
		}
	}
	return thumb.Size{}
}

// updatePreview renders the selected video's thumbnail if it, or the space for
// it, has changed.
func (m *Model) updatePreview() {
	video, ok := m.list.SelectedItem().(model.Video)
	if !ok || !m.split() {
		return
	}
	size := m.previewSize(video)
	img := m.images[video.ID]
	if img == nil || size.Rows == 0 || (m.preview.id == video.ID && m.preview.size == size) {
		return
	}
	m.preview = preview{id: video.ID, size: size, lines: thumb.RenderHalfBlock(img, size.Cols, size.Rows)}
}

// fit cuts s down to the given number of columns and rows.
func fit(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	lines = lines[:min(len(lines), max(height, 1))]
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}
	return strings.Join(lines, "\n")
}

func oneLine(s string, width int) string {
	return ansi.Truncate(strings.Join(strings.Fields(s), " "), width, "…")
}
