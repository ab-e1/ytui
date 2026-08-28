package thumb

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
)

type GraphicsProtocol int

const (
	ProtocolHalfBlock GraphicsProtocol = iota
	ProtocolKitty
	ProtocolITerm2
)

// DetectGraphicsProtocol auto-detects terminal graphics capabilities based on environment signals.
func DetectGraphicsProtocol() GraphicsProtocol {
	termProg := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	term := strings.ToLower(os.Getenv("TERM"))

	if os.Getenv("KITTY_WINDOW_ID") != "" || termProg == "kitty" || strings.Contains(term, "kitty") || termProg == "ghostty" || os.Getenv("WEZTERM_PANE") != "" {
		return ProtocolKitty
	}

	if termProg == "iterm.app" || termProg == "wezterm" {
		return ProtocolITerm2
	}

	return ProtocolHalfBlock
}

// EncodePNG converts an image.Image into valid PNG format bytes for Kitty protocol f=100.
func EncodePNG(img image.Image) ([]byte, error) {
	if img == nil {
		return nil, fmt.Errorf("nil image")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// RenderKitty renders PNG bytes using Kitty graphics protocol with C=1 cursor movement inhibition and 4096-byte chunking.
func RenderKitty(pngBytes []byte, cols, rows int) []string {
	if len(pngBytes) == 0 {
		return makePlaceholder(cols, rows)
	}

	b64Data := base64.StdEncoding.EncodeToString(pngBytes)
	chunkSize := 4096
	var sb strings.Builder

	// Clear previous Kitty image placements
	sb.WriteString("\x1b_Ga=d,d=a\x1b\\")

	// Split Base64 payload into 4096-byte chunks per Kitty specification.
	// C=1 inhibits cursor movement so Kitty places the image without scrolling the TUI window!
	for i := 0; i < len(b64Data); i += chunkSize {
		end := i + chunkSize
		mVal := 1
		if end >= len(b64Data) {
			end = len(b64Data)
			mVal = 0
		}
		chunk := b64Data[i:end]

		if i == 0 {
			// First chunk specifies action (a=T), format (f=100 PNG), cols (c), rows (r), and C=1 (inhibit cursor movement)
			sb.WriteString(fmt.Sprintf("\x1b_Ga=T,f=100,c=%d,r=%d,C=1,m=%d;%s\x1b\\", cols, rows, mVal, chunk))
		} else {
			// Subsequent chunks specify mVal (m=1 or m=0)
			sb.WriteString(fmt.Sprintf("\x1b_Gm=%d;%s\x1b\\", mVal, chunk))
		}
	}

	lines := make([]string, rows)
	lines[0] = sb.String()
	space := strings.Repeat(" ", cols)
	for i := 1; i < rows; i++ {
		lines[i] = space
	}

	return lines
}

// RenderITerm2 renders JPEG/PNG bytes using iTerm2 inline image protocol.
func RenderITerm2(imgBytes []byte, cols, rows int) []string {
	if len(imgBytes) == 0 {
		return makePlaceholder(cols, rows)
	}

	b64Data := base64.StdEncoding.EncodeToString(imgBytes)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\x1b]1337;File=inline=1;width=%dcell;height=%dcell;preserveAspectRatio=1:%s\a", cols, rows, b64Data))

	lines := make([]string, rows)
	lines[0] = sb.String()
	space := strings.Repeat(" ", cols)
	for i := 1; i < rows; i++ {
		lines[i] = space
	}

	return lines
}
