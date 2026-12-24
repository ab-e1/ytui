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
	thumbSizeFlag := flag.String("t", "auto", "Largest preview thumbnail: auto (as big as fits), small, medium, large or off")
	graphicsFlag := flag.String("g", "auto", "How to draw thumbnails: auto, kitty (real images, for Kitty and Ghostty) or blocks")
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
	thumbCols, err := thumb.ParseMaxCols(*thumbSizeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v.\n", err)
		os.Exit(2)
	}
	var kitty *thumb.Kitty
	switch {
	case *graphicsFlag == "kitty", *graphicsFlag == "auto" && thumb.SupportsPlaceholders(os.Getenv):
		kitty = thumb.NewKitty(os.Stdout, os.Getenv("TMUX") != "")
	case *graphicsFlag != "auto" && *graphicsFlag != "blocks":
		fmt.Fprintf(os.Stderr, "Error: -g must be auto, kitty or blocks, got '%s'.\n", *graphicsFlag)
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
			Query:     strings.TrimSpace(strings.Join(flag.Args(), " ")),
			Limit:     *limitFlag,
			Player:    *playerFlag,
			ThumbCols: thumbCols,
			Kitty:     kitty,
			History:   store,
			Notice:    notice,
		}),
		tea.WithAltScreen(),
	)

	final, err := p.Run()
	if m, ok := final.(ui.Model); ok {
		m.Close()
	}
	if kitty != nil {
		kitty.Close()
	}
	if err != nil {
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
