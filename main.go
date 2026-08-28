package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"ytui/internal/thumb"
	"ytui/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

// kittyWriter wraps an io.Writer and prepends the Kitty graphics delete-all
// command to every write. This operates BELOW Bubble Tea's line-diff renderer,
// ensuring stale images are always cleared before each frame — even when
// Bubble Tea skips unchanged lines.
type kittyWriter struct {
	inner io.Writer
}

func (w *kittyWriter) Write(p []byte) (int, error) {
	// Delete all Kitty image placements before every frame write
	w.inner.Write([]byte("\x1b_Ga=d,d=a\x1b\\"))
	return w.inner.Write(p)
}

func main() {
	limitFlag := flag.Int("n", 15, "Number of search results to fetch")
	playerFlag := flag.String("m", "mpv", "Media player binary to use")
	thumbSizeFlag := flag.String("t", "medium", "Thumbnail size: small (7x2), medium (12x3), large (16x4)")
	flag.Parse()

	// Prerequisite checks
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		fmt.Fprintf(os.Stderr, "Error: 'yt-dlp' binary not found in PATH.\n")
		fmt.Fprintf(os.Stderr, "Please install yt-dlp to use ytui (e.g., sudo dnf install yt-dlp or pip install yt-dlp)\n")
		os.Exit(1)
	}

	if _, err := exec.LookPath(*playerFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: media player '%s' not found in PATH.\n", *playerFlag)
		fmt.Fprintf(os.Stderr, "Please install mpv to stream videos with ytui.\n")
		os.Exit(1)
	}

	initialQuery := strings.Join(flag.Args(), " ")

	opts := []tea.ProgramOption{tea.WithAltScreen()}

	// Wrap stdout with Kitty graphics cleanup writer if terminal supports it
	if thumb.DetectGraphicsProtocol() == thumb.ProtocolKitty {
		opts = append(opts, tea.WithOutput(&kittyWriter{inner: os.Stdout}))
	}

	p := tea.NewProgram(
		ui.NewModel(initialQuery, *limitFlag, *playerFlag, *thumbSizeFlag),
		opts...,
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running ytui: %v\n", err)
		os.Exit(1)
	}
}
