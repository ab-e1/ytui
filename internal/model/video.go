package model

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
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

	Views    int64     // 0 when unknown
	Watching int64     // current viewers of a live stream, 0 when unknown
	Uploaded time.Time // approximate; zero when unknown
	Live     bool
	Upcoming bool

	Description string
	ChannelURL  string // empty when unknown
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

	ViewCount           *float64 `json:"view_count"`
	ConcurrentViewCount *float64 `json:"concurrent_view_count"`
	Timestamp           *float64 `json:"timestamp"`
	UploadDate          string   `json:"upload_date"`
	LiveStatus          string   `json:"live_status"`

	Description string `json:"description"`
	ChannelURL  string `json:"channel_url"`
	// Set instead of the channel when listing a channel's own videos.
	PlaylistChannel  string `json:"playlist_channel"`
	PlaylistUploader string `json:"playlist_uploader"`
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

	channel := cleanText(item.Channel)
	if channel == "" {
		channel = cleanText(item.Uploader)
	}
	if channel == "" {
		channel = cleanText(item.PlaylistChannel)
	}
	if channel == "" {
		channel = cleanText(item.PlaylistUploader)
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
	if !isHTTP(webURL) {
		webURL = item.URL
	}
	if !isHTTP(webURL) {
		webURL = "https://www.youtube.com/watch?v=" + videoID
	}

	title := cleanText(item.Title)
	if title == "" {
		title = "Untitled Video (" + videoID + ")"
	}

	video := &Video{
		ID:           cleanText(videoID),
		Title:        title,
		Channel:      channel,
		Duration:     cleanText(durStr),
		ThumbnailURL: thumb,
		URL:          webURL,
		WebpageURL:   webURL,
		Live:         item.LiveStatus == "is_live",
		Upcoming:     item.LiveStatus == "is_upcoming",
	}
	video.Description = cleanText(item.Description)
	if u, ok := YouTubeURL(item.ChannelURL); ok {
		video.ChannelURL = u
	}
	if item.ViewCount != nil {
		video.Views = int64(*item.ViewCount)
	}
	if item.ConcurrentViewCount != nil {
		video.Watching = int64(*item.ConcurrentViewCount)
	}
	if item.Timestamp != nil {
		video.Uploaded = time.Unix(int64(*item.Timestamp), 0).UTC()
	} else if t, err := time.Parse("20060102", item.UploadDate); err == nil {
		video.Uploaded = t
	}
	return video, nil
}

// YouTubeURL recognises links to YouTube, with or without https://.
func YouTubeURL(s string) (string, bool) {
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return "", false
	}
	if !isHTTP(s) {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || len(u.Path) < 2 {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if host == "youtu.be" || host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") {
		return u.String(), true
	}
	return "", false
}

func isHTTP(u string) bool {
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")
}

// cleanText makes remote text safe to print on one terminal line: control
// characters could otherwise inject escape sequences, and bidirectional
// overrides could scramble the rest of the row.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
			return -1
		case unicode.IsControl(r), r == 0x2028, r == 0x2029:
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// FormatCount shortens a count the way YouTube does: 950, 1.2K, 34M.
func FormatCount(n int64) string {
	for _, u := range []struct {
		size   int64
		suffix string
	}{{1e9, "B"}, {1e6, "M"}, {1e3, "K"}} {
		if n < u.size {
			continue
		}
		whole, tenth := n/u.size, n%u.size*10/u.size
		if whole < 10 && tenth > 0 {
			return fmt.Sprintf("%d.%d%s", whole, tenth, u.suffix)
		}
		return fmt.Sprintf("%d%s", whole, u.suffix)
	}
	return fmt.Sprint(n)
}

// FormatAge describes how long ago t was. yt-dlp only knows approximate dates
// in search results ("3 years ago"), so nothing finer than that is shown.
func FormatAge(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	age := max(now.Sub(t), 0)
	days := int(age / (24 * time.Hour))
	if t.Unix()%86400 == 0 {
		// Only the day is known: round to the nearest one.
		days = int((age + 12*time.Hour) / (24 * time.Hour))
		if days == 0 {
			return "today"
		}
	}
	switch {
	case days >= 365:
		return ago(days/365, "year")
	case days >= 28:
		return ago((days+2)/30, "month") // +2 absorbs short months
	case days >= 7:
		return ago(days/7, "week")
	case days >= 1:
		return ago(days, "day")
	case age >= time.Hour:
		return ago(int(age/time.Hour), "hour")
	case age >= time.Minute:
		return ago(int(age/time.Minute), "minute")
	}
	return "just now"
}

func ago(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s ago", n, unit)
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
