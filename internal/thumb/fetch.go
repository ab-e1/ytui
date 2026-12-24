package thumb

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"
)

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
}

const maxImageBytes = 8 << 20

// ConstructJPEGURL builds a guaranteed JPEG thumbnail URL for YouTube videos.
func ConstructJPEGURL(videoID string) string {
	if videoID == "" {
		return ""
	}
	return fmt.Sprintf("https://i.ytimg.com/vi/%s/mqdefault.jpg", videoID)
}

// Fetch downloads the thumbnail for a video, trying fallbackURL if YouTube's
// standard JPEG is unavailable.
func Fetch(ctx context.Context, videoID, fallbackURL string) (image.Image, error) {
	primaryURL := ConstructJPEGURL(videoID)

	img, err := fetchImage(ctx, primaryURL)
	if err != nil && ctx.Err() == nil && fallbackURL != "" && fallbackURL != primaryURL {
		img, err = fetchImage(ctx, fallbackURL)
	}
	return img, err
}

func fetchImage(ctx context.Context, url string) (image.Image, error) {
	if url == "" {
		return nil, fmt.Errorf("empty URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http error %d fetching %s", resp.StatusCode, url)
	}

	img, _, err := image.Decode(io.LimitReader(resp.Body, maxImageBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}
