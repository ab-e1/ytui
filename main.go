package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"ytui/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	limitFlag := flag.Int("n", 15, "Number of search results to fetch")
	playerFlag := flag.String("m", "mpv", "Media player binary to use")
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

	p := tea.NewProgram(
		ui.NewModel(initialQuery, *limitFlag, *playerFlag),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running ytui: %v\n", err)
		os.Exit(1)
	}
}
