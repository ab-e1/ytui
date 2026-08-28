package ytdlp

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// PlayFinishedMsg is emitted when mpv exits.
type PlayFinishedMsg struct {
	VideoURL string
	Err      error
}

// PlayVideoCmd uses tea.ExecProcess to cleanly suspend Bubble Tea, run mpv in the foreground, and restore the UI on exit.
func PlayVideoCmd(mpvBinary, videoURL string) tea.Cmd {
	if mpvBinary == "" {
		mpvBinary = "mpv"
	}

	mpvPath, err := exec.LookPath(mpvBinary)
	if err != nil {
		return func() tea.Msg {
			return PlayFinishedMsg{
				VideoURL: videoURL,
				Err:      fmt.Errorf("player '%s' not found in PATH. Please install mpv", mpvBinary),
			}
		}
	}

	cmd := exec.Command(mpvPath, videoURL)

	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return PlayFinishedMsg{
			VideoURL: videoURL,
			Err:      err,
		}
	})
}
