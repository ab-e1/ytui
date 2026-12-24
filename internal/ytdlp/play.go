package ytdlp

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"ytui/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// PlayFinishedMsg is emitted when the player exits.
type PlayFinishedMsg struct {
	Video model.Video
	Err   error
}

// PlayVideoCmd suspends Bubble Tea, runs the player in the foreground, and
// restores the UI on exit.
func PlayVideoCmd(player string, video model.Video, audioOnly bool) tea.Cmd {
	fail := func(err error) tea.Cmd {
		return func() tea.Msg { return PlayFinishedMsg{Video: video, Err: err} }
	}

	args, err := playerArgs(player, video.URL, audioOnly)
	if err != nil {
		return fail(err)
	}
	path, err := exec.LookPath(player)
	if err != nil {
		return fail(fmt.Errorf("player '%s' not found in PATH", player))
	}

	return tea.ExecProcess(exec.Command(path, args...), func(err error) tea.Msg {
		if err != nil {
			err = fmt.Errorf("%s: %w", PlayerName(player), err)
		}
		return PlayFinishedMsg{Video: video, Err: err}
	})
}

// PlayerName is the player's display name: its file name without a path.
func PlayerName(player string) string {
	return strings.TrimSuffix(filepath.Base(player), ".exe")
}

func playerArgs(player, url string, audioOnly bool) ([]string, error) {
	if !audioOnly {
		return []string{url}, nil
	}
	if PlayerName(player) != "mpv" {
		return nil, fmt.Errorf("audio-only playback needs mpv, not %s", PlayerName(player))
	}
	return []string{"--no-video", url}, nil
}
