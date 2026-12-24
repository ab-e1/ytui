package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"ytui/internal/history"
	"ytui/internal/thumb"
	"ytui/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	limitFlag := flag.Int("n", 15, "Number of search results to fetch")
	playerFlag := flag.String("m", "mpv", "Media player binary to use")
	thumbSizeFlag := flag.String("t", "medium", "Largest preview thumbnail: small (24x7), medium (32x9) or large (48x14)")
	noHistoryFlag := flag.Bool("no-history", false, "Don't read or save search and watch history")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: ytui [flags] [search query]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *limitFlag < 1 {
		fmt.Fprintf(os.Stderr, "Error: -n must be at least 1, got %d.\n", *limitFlag)
		os.Exit(2)
	}
	thumbSizes := thumb.SizesUpTo(*thumbSizeFlag)
	if thumbSizes == nil {
		fmt.Fprintf(os.Stderr, "Error: -t must be small, medium or large, got '%s'.\n", *thumbSizeFlag)
		os.Exit(2)
	}

	// Prerequisite checks
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		fmt.Fprintf(os.Stderr, "Error: 'yt-dlp' binary not found in PATH.\n")
		fmt.Fprintf(os.Stderr, "Please install yt-dlp to use ytui (e.g., sudo dnf install yt-dlp or pip install yt-dlp)\n")
		os.Exit(1)
	}

	if _, err := exec.LookPath(*playerFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: media player '%s' not found in PATH.\n", *playerFlag)
		fmt.Fprintf(os.Stderr, "Please install mpv, or choose another player with -m.\n")
		os.Exit(1)
	}

	store, notice := openHistory(*noHistoryFlag)

	p := tea.NewProgram(
		ui.NewModel(ui.Options{
			Query:      strings.TrimSpace(strings.Join(flag.Args(), " ")),
			Limit:      *limitFlag,
			Player:     *playerFlag,
			ThumbSizes: thumbSizes,
			History:    store,
			Notice:     notice,
		}),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running ytui: %v\n", err)
		os.Exit(1)
	}
}

// openHistory never fails: without a usable file, history lasts only until
// ytui quits, and the notice says why.
func openHistory(disabled bool) (store *history.Store, notice string) {
	path := ""
	var err error
	if !disabled {
		path, err = history.DefaultPath()
	}
	store, openErr := history.Open(path)
	if err == nil {
		err = openErr
	}
	if err != nil {
		notice = fmt.Sprintf("History is off for this session: %v", err)
	}
	return store, notice
}
