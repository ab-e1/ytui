package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// Video represents a YouTube video result item.
type Video struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Channel      string `json:"channel"`
	Duration     string `json:"duration_string"`
	ThumbnailURL string `json:"thumbnail"`
	URL          string `json:"url"`
	WebpageURL   string `json:"webpage_url"`
}

// rawYTDLPItem matches the JSON object schema output by yt-dlp --dump-json --flat-playlist
type rawYTDLPItem struct {
	Type        string      `json:"_type"`
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Uploader    string      `json:"uploader"`
	Channel     string      `json:"channel"`
	Duration    interface{} `json:"duration"`
	DurationStr string      `json:"duration_string"`
	Thumbnail   string      `json:"thumbnail"`
	Thumbnails  []struct {
		URL string `json:"url"`
	} `json:"thumbnails"`
	URL        string `json:"url"`
	WebpageURL string `json:"webpage_url"`
}

// ParseYTDLPItem parses a single JSON line output by yt-dlp flat playlist search.
func ParseYTDLPItem(data []byte) (*Video, error) {
	var item rawYTDLPItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, err
	}

	// Skip non-video entries like playlists or channel cards
	if item.Type == "playlist" || item.Type == "channel" {
		return nil, fmt.Errorf("skipping non-video entry type: %s", item.Type)
	}

	videoID := item.ID
	if videoID == "" && item.URL != "" {
		videoID = item.URL
	}
	if videoID == "" {
		return nil, fmt.Errorf("missing video ID")
	}

	channel := item.Channel
	if channel == "" {
		channel = item.Uploader
	}
	if channel == "" {
		channel = "Unknown Channel"
	}

	durStr := item.DurationStr
	if durStr == "" && item.Duration != nil {
		switch v := item.Duration.(type) {
		case float64:
			durStr = formatDuration(int(v))
		case int:
			durStr = formatDuration(v)
		case string:
			durStr = v
		}
	}
	if durStr == "" {
		durStr = "N/A"
	}

	thumb := item.Thumbnail
	if thumb == "" && len(item.Thumbnails) > 0 {
		thumb = item.Thumbnails[len(item.Thumbnails)-1].URL
	}

	webURL := item.WebpageURL
	if webURL == "" {
		if item.URL != "" && (len(item.URL) > 10 || item.URL == videoID) {
			if len(item.URL) == 11 {
				webURL = "https://www.youtube.com/watch?v=" + item.URL
			} else {
				webURL = item.URL
			}
		} else {
			webURL = "https://www.youtube.com/watch?v=" + videoID
		}
	}

	title := item.Title
	if title == "" {
		title = "Untitled Video (" + videoID + ")"
	}

	return &Video{
		ID:           videoID,
		Title:        title,
		Channel:      channel,
		Duration:     durStr,
		ThumbnailURL: thumb,
		URL:          webURL,
		WebpageURL:   webURL,
	}, nil
}

func formatDuration(seconds int) string {
	if seconds <= 0 {
		return "N/A"
	}
	d := time.Duration(seconds) * time.Second
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// FilterValue satisfies the list.Item interface for bubbles/list filtering
func (v Video) FilterValue() string {
	return v.Title + " " + v.Channel
}
