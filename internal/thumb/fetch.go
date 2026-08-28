package thumb

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
}

func ConstructJPEGURL(videoID string) string {
	if videoID == "" {
		return ""
	}
	return fmt.Sprintf("https://i.ytimg.com/vi/%s/mqdefault.jpg", videoID)
}

// FetchAndRender downloads the thumbnail for a video and renders it using either
// Kitty / iTerm2 native pixel graphics (if supported) or smooth half-block fallback.
func FetchAndRender(ctx context.Context, videoID, fallbackURL string, cols, rows int) ([]string, error) {
	primaryURL := ConstructJPEGURL(videoID)

	imgBytes, img, err := fetchImageAndBytes(ctx, primaryURL)
	if err != nil && fallbackURL != "" && fallbackURL != primaryURL {
		imgBytes, img, err = fetchImageAndBytes(ctx, fallbackURL)
	}

	if err != nil {
		placeholderLine := strings.Repeat(" ", cols)
		res := make([]string, rows)
		for i := 0; i < rows; i++ {
			res[i] = placeholderLine
		}
		return res, err
	}

	proto := DetectGraphicsProtocol()
	switch proto {
	case ProtocolKitty:
		if img != nil {
			pngBytes, err := EncodePNG(img)
			if err == nil && len(pngBytes) > 0 {
				return RenderKitty(pngBytes, cols, rows), nil
			}
		}
	case ProtocolITerm2:
		if len(imgBytes) > 0 {
			return RenderITerm2(imgBytes, cols, rows), nil
		}
	}

	return RenderHalfBlock(img, cols, rows), nil
}

func fetchImageAndBytes(ctx context.Context, url string) ([]byte, image.Image, error) {
	if url == "" {
		return nil, nil, fmt.Errorf("empty URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("http error %d fetching %s", resp.StatusCode, url)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read body: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data, nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return data, img, nil
}
