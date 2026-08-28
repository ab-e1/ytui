package thumb

import (
	"testing"
)

func TestConstructJPEGURL(t *testing.T) {
	videoID := "dQw4w9WgXcQ"
	expected := "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg"

	url := ConstructJPEGURL(videoID)
	if url != expected {
		t.Errorf("expected URL '%s', got '%s'", expected, url)
	}

	if ConstructJPEGURL("") != "" {
		t.Errorf("expected empty string for empty video ID")
	}
}
