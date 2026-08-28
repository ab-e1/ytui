package thumb

import (
	"os"
	"testing"
)

func TestDetectGraphicsProtocol(t *testing.T) {
	os.Setenv("KITTY_WINDOW_ID", "12345")
	defer os.Unsetenv("KITTY_WINDOW_ID")

	proto := DetectGraphicsProtocol()
	if proto != ProtocolKitty {
		t.Errorf("expected ProtocolKitty when KITTY_WINDOW_ID is set, got %v", proto)
	}
}

func TestRenderKitty_ValidBytes(t *testing.T) {
	data := []byte("fake-jpeg-data")
	lines := RenderKitty(data, 32, 10)

	if len(lines) != 10 {
		t.Fatalf("expected 10 output lines, got %d", len(lines))
	}
	if len(lines[0]) == 0 {
		t.Fatal("expected non-empty output line for Kitty protocol payload")
	}
}
