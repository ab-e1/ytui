package model

import (
	"testing"
	"time"
)

func TestParseYTDLPItem_ValidVideo(t *testing.T) {
	jsonLine := []byte(`{
		"_type": "url",
		"id": "dQw4w9WgXcQ",
		"title": "Rick Astley - Never Gonna Give You Up",
		"uploader": "Rick Astley",
		"duration": 213,
		"duration_string": "3:33",
		"thumbnail": "https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg"
	}`)

	video, err := ParseYTDLPItem(jsonLine)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if video.ID != "dQw4w9WgXcQ" {
		t.Errorf("expected ID 'dQw4w9WgXcQ', got '%s'", video.ID)
	}
	if video.Title != "Rick Astley - Never Gonna Give You Up" {
		t.Errorf("unexpected title: %s", video.Title)
	}
	if video.Channel != "Rick Astley" {
		t.Errorf("unexpected channel: %s", video.Channel)
	}
	if video.Duration != "3:33" {
		t.Errorf("expected duration '3:33', got '%s'", video.Duration)
	}
}

func TestParseYTDLPItem_SkipChannelOrPlaylist(t *testing.T) {
	jsonLine := []byte(`{
		"_type": "channel",
		"id": "UCuAXFkgj1739VM80530Hqig",
		"title": "Golang Channel"
	}`)

	_, err := ParseYTDLPItem(jsonLine)
	if err == nil {
		t.Fatal("expected error skipping channel type, got nil")
	}
}

func TestParseYTDLPItem_Metadata(t *testing.T) {
	v, err := ParseYTDLPItem([]byte(`{"id":"abc","title":"t","view_count":1234567,"timestamp":1700000000,"url":"https://www.youtube.com/shorts/abc"}`))
	if err != nil {
		t.Fatal(err)
	}
	if v.Views != 1234567 || v.Uploaded.Unix() != 1700000000 || v.Live {
		t.Errorf("unexpected metadata: %+v", v)
	}
	if v.URL != "https://www.youtube.com/shorts/abc" {
		t.Errorf("unexpected URL %q", v.URL)
	}

	v, err = ParseYTDLPItem([]byte(`{"id":"abc","live_status":"is_live","concurrent_view_count":42,"view_count":null,"upload_date":"20240102"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !v.Live || v.Watching != 42 || v.Uploaded.Format("2006-01-02") != "2024-01-02" {
		t.Errorf("unexpected live metadata: %+v", v)
	}
}

func TestParseYTDLPItem_UntrustedText(t *testing.T) {
	v, err := ParseYTDLPItem([]byte(`{"id":"abc","title":"a\u001b[2Jb\nc\u202ed","url":"--script=evil.lua"}`))
	if err != nil {
		t.Fatal(err)
	}
	if v.Title != "a [2Jb cd" {
		t.Errorf("title not sanitised: %q", v.Title)
	}
	if v.URL != "https://www.youtube.com/watch?v=abc" {
		t.Errorf("non-http URL must not reach the player: %q", v.URL)
	}
}

func TestFormatCount(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1K", 1234: "1.2K", 34567: "34K", 999999: "999K", 5_600_000: "5.6M", 2_000_000_000: "2B"} {
		if got := FormatCount(n); got != want {
			t.Errorf("FormatCount(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestFormatAge(t *testing.T) {
	now := time.Date(2026, 3, 1, 15, 30, 0, 0, time.UTC)
	midnight := now.Truncate(24 * time.Hour)
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{time.Time{}, ""},
		{now.Add(time.Hour), "just now"},
		{now.Add(-5 * time.Minute), "5 minutes ago"},
		{now.Add(-time.Hour), "1 hour ago"},
		{now.AddDate(0, 0, -6), "6 days ago"},
		{now.AddDate(0, 0, -14), "2 weeks ago"},
		{now.AddDate(0, -1, 0), "1 month ago"},
		{now.AddDate(0, -2, 0), "2 months ago"},
		{now.AddDate(0, -11, 0), "11 months ago"},
		{now.AddDate(-1, 0, 0), "1 year ago"},
		{now.AddDate(-12, 0, 0), "12 years ago"},
		{midnight, "1 day ago"},
	} {
		if got := FormatAge(c.at, now); got != c.want {
			t.Errorf("FormatAge(%v) = %q, want %q", c.at, got, c.want)
		}
	}
}

func TestYouTubeURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.youtube.com/watch?v=abc&list=PL1": "https://www.youtube.com/watch?v=abc&list=PL1",
		"youtu.be/abc":                    "https://youtu.be/abc",
		"m.youtube.com/@golang":           "https://m.youtube.com/@golang",
		"youtube.com":                     "",
		"youtube.com/ review":             "",
		"https://notyoutube.com/watch":    "",
		"https://youtube.com.evil.org/x":  "",
		"how does youtube.com/watch work": "",
		"cats":                            "",
	} {
		if got, ok := YouTubeURL(in); got != want || ok != (want != "") {
			t.Errorf("YouTubeURL(%q) = %q, %v", in, got, ok)
		}
	}
}

func TestParseYTDLPItem_ChannelListing(t *testing.T) {
	v, err := ParseYTDLPItem([]byte(`{"id":"abc","channel":null,"playlist_channel":"Go","channel_url":"https://www.youtube.com/channel/UC1","description":"line\none"}`))
	if err != nil {
		t.Fatal(err)
	}
	if v.Channel != "Go" || v.ChannelURL != "https://www.youtube.com/channel/UC1" || v.Description != "line one" {
		t.Errorf("%+v", v)
	}
}
