package thumb

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderHalfBlock_SyntheticGrid(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})   // top-left red
	img.Set(1, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})   // top-right green
	img.Set(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})   // bot-left blue
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 0, A: 255}) // bot-right yellow

	lines := RenderHalfBlock(img, 4, 2)

	if len(lines) != 2 {
		t.Fatalf("expected 2 output lines, got %d", len(lines))
	}
	if len(lines[0]) == 0 {
		t.Fatal("expected non-empty output for line 0")
	}
}

func TestRenderHalfBlock_NilImage(t *testing.T) {
	lines := RenderHalfBlock(nil, 12, 3)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines for nil image, got %d", len(lines))
	}
	if len(lines[0]) != 12 || len(lines[1]) != 12 || len(lines[2]) != 12 {
		t.Errorf("expected 12-space placeholders for nil image")
	}
}
