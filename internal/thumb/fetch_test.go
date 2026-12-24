package thumb

import (
	"context"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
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

func TestFetchImage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok" {
			http.NotFound(w, r)
			return
		}
		jpeg.Encode(w, image.NewRGBA(image.Rect(0, 0, 32, 18)), nil)
	}))
	defer srv.Close()

	img, err := fetchImage(context.Background(), srv.URL+"/ok")
	if err != nil || img.Bounds().Dx() != 32 {
		t.Fatalf("got %v, %v", img, err)
	}
	if _, err := fetchImage(context.Background(), srv.URL+"/missing"); err == nil {
		t.Error("expected an error for a missing image")
	}
}
