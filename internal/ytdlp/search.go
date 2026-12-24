package ytdlp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"ytui/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// SearchResultMsg is sent when a yt-dlp search completes or errors out.
type SearchResultMsg struct {
	Seq    uint64 // identifies the search, so late replies can be ignored
	Query  string
	Videos []model.Video
	Err    error
}

// SearchCmd searches YouTube through yt-dlp for up to limit videos. If query is
// a YouTube link, it lists that video, playlist or channel instead.
func SearchCmd(ctx context.Context, seq uint64, query string, limit int) tea.Cmd {
	return func() tea.Msg {
		videos, err := search(ctx, query, limit)
		return SearchResultMsg{Seq: seq, Query: query, Videos: videos, Err: err}
	}
}

func search(ctx context.Context, query string, limit int) ([]model.Video, error) {
	path, err := exec.LookPath("yt-dlp")
	if err != nil {
		return nil, errors.New("yt-dlp not found in PATH. Please install yt-dlp")
	}

	var stdout, stderr bytes.Buffer
	target := fmt.Sprintf("ytsearch%d:%s", limit, query)
	if link, ok := model.YouTubeURL(query); ok {
		target = link
	}
	cmd := exec.CommandContext(ctx, path, target,
		"--playlist-end", strconv.Itoa(limit),
		"--no-playlist", // for links to a video that is part of a playlist
		"--dump-json", "--flat-playlist", "--no-warnings",
		"--extractor-args", "youtubetab:approximate_date",
	)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// Don't wait forever on helpers that outlive a cancelled yt-dlp.
	cmd.WaitDelay = time.Second
	runErr := cmd.Run()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	var videos []model.Video
	seen := make(map[string]bool)
	for line := range bytes.Lines(stdout.Bytes()) {
		video, err := model.ParseYTDLPItem(line)
		if err != nil || seen[video.ID] {
			continue
		}
		seen[video.ID] = true
		videos = append(videos, *video)
	}

	if len(videos) > 0 {
		return videos, nil
	}
	if runErr != nil {
		return nil, describeFailure(stderr.String(), runErr)
	}
	return nil, fmt.Errorf("no results found for '%s'", query)
}

// describeFailure picks the line of yt-dlp's stderr that explains the failure.
func describeFailure(stderr string, runErr error) error {
	last := ""
	for line := range strings.Lines(stderr) {
		line = strings.TrimSpace(line)
		if msg, ok := strings.CutPrefix(line, "ERROR:"); ok {
			return fmt.Errorf("yt-dlp: %s", strings.TrimSpace(msg))
		}
		if line != "" {
			last = line
		}
	}
	if last != "" {
		return fmt.Errorf("yt-dlp: %s", last)
	}
	return fmt.Errorf("yt-dlp failed: %w", runErr)
}
