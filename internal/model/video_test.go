package model

import (
	"testing"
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
