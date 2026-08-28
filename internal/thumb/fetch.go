package thumb

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
}

// ConstructJPEGURL builds a guaranteed JPEG thumbnail URL for YouTube videos.
func ConstructJPEGURL(videoID string) string {
	if videoID == "" {
		return ""
	}
	return fmt.Sprintf("https://i.ytimg.com/vi/%s/mqdefault.jpg", videoID)
}

// FetchAndRender downloads the thumbnail for a video and renders it into a multi-line half-block string block.
func FetchAndRender(ctx context.Context, videoID, fallbackURL string, cols, rows int) ([]string, error) {
	primaryURL := ConstructJPEGURL(videoID)

	img, err := fetchImage(ctx, primaryURL)
	if err != nil && fallbackURL != "" && fallbackURL != primaryURL {
		img, err = fetchImage(ctx, fallbackURL)
	}

	if err != nil {
		placeholderLine := strings.Repeat(" ", cols)
		res := make([]string, rows)
		for i := 0; i < rows; i++ {
			res[i] = placeholderLine
		}
		return res, err
	}

	return RenderHalfBlock(img, cols, rows), nil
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

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}
