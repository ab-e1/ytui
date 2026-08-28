package thumb

import (
	"encoding/base64"
	"fmt"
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

// RenderKitty renders raw JPEG image bytes using the Kitty graphics protocol.
func RenderKitty(imgBytes []byte, cols, rows int) []string {
	if len(imgBytes) == 0 {
		return makePlaceholder(cols, rows)
	}

	b64Data := base64.StdEncoding.EncodeToString(imgBytes)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\x1b_Ga=T,f=100,c=%d,r=%d,m=0;%s\x1b\\", cols, rows, b64Data))

	lines := make([]string, rows)
	lines[0] = sb.String()
	space := strings.Repeat(" ", cols)
	for i := 1; i < rows; i++ {
		lines[i] = space
	}

	return lines
}

// RenderITerm2 renders raw JPEG image bytes using the iTerm2 inline image protocol.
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
