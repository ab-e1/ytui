package ytdlp

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"ytui/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// SearchResultMsg is sent when a yt-dlp search completes or errors out.
type SearchResultMsg struct {
	Query  string
	Videos []model.Video
	Err    error
}

// SearchCmd runs `yt-dlp "ytsearchN:<query>" --dump-json --flat-playlist` and parses results into []model.Video
func SearchCmd(ctx context.Context, query string, limit int) tea.Cmd {
	return func() tea.Msg {
		if query == "" {
			return SearchResultMsg{Query: query, Videos: nil, Err: nil}
		}

		ytDLPPath, err := exec.LookPath("yt-dlp")
		if err != nil {
			return SearchResultMsg{
				Query: query,
				Err:   fmt.Errorf("yt-dlp not found in PATH. Please install yt-dlp"),
			}
		}

		if limit <= 0 {
			limit = 15
		}

		searchArg := fmt.Sprintf("ytsearch%d:%s", limit, query)
		cmd := exec.CommandContext(ctx, ytDLPPath, searchArg, "--dump-json", "--flat-playlist", "--no-warnings")

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return SearchResultMsg{Query: query, Err: fmt.Errorf("failed to open stdout pipe: %w", err)}
		}

		if err := cmd.Start(); err != nil {
			return SearchResultMsg{Query: query, Err: fmt.Errorf("failed to start yt-dlp search: %w", err)}
		}

		var videos []model.Video
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)

		for scanner.Scan() {
			select {
			case <-ctx.Done():
				_ = cmd.Process.Kill()
				return SearchResultMsg{Query: query, Err: ctx.Err()}
			default:
			}

			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}

			video, err := model.ParseYTDLPItem(line)
			if err != nil {
				continue
			}
			videos = append(videos, *video)
		}

		_ = cmd.Wait()

		if ctx.Err() != nil {
			return SearchResultMsg{Query: query, Err: ctx.Err()}
		}

		if len(videos) == 0 {
			return SearchResultMsg{Query: query, Videos: nil, Err: fmt.Errorf("no results found for '%s'", query)}
		}

		return SearchResultMsg{Query: query, Videos: videos, Err: nil}
	}
}
