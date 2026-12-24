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

const (
	maxImageBytes = 8 << 20
	// sharpWidth is plenty for a preview, and keeps uploads to the terminal
	// small enough for slow connections.
	sharpWidth = 640
)

var (
	httpClient = &http.Client{Timeout: 5 * time.Second}
	imageHost  = "https://i.ytimg.com"
)

// Fetch downloads a small thumbnail, quick enough to load for every result. It
// tries fallbackURL if YouTube's standard image is missing.
func Fetch(ctx context.Context, videoID, fallbackURL string) (*image.RGBA, error) {
	img, err := fetchImage(ctx, imageURL(videoID, "mqdefault"))
	if err != nil && ctx.Err() == nil && fallbackURL != "" {
		img, err = fetchImage(ctx, fallbackURL)
	}
	if err != nil {
		return nil, err
	}
	return shrink(img, sharpWidth), nil
}

// FetchSharp downloads a detailed thumbnail. Older videos don't have one.
func FetchSharp(ctx context.Context, videoID string) (*image.RGBA, error) {
	img, err := fetchImage(ctx, imageURL(videoID, "hq720"))
	if err != nil {
		return nil, err
	}
	return shrink(img, sharpWidth), nil
}

func imageURL(videoID, name string) string {
	return fmt.Sprintf("%s/vi/%s/%s.jpg", imageHost, videoID, name)
}

func fetchImage(ctx context.Context, url string) (*image.RGBA, error) {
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
	return toRGBA(img), nil
}
