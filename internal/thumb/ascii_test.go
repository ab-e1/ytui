package thumb

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderHalfBlock_SyntheticGrid(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})   // top-left red
	img.Set(1, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})   // top-right green
	img.Set(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})   // bot-left blue
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 0, A: 255}) // bot-right yellow

	lines := RenderHalfBlock(img, 2, 1)

	if len(lines[0]) == 0 {
		t.Fatal("expected non-empty output for line 0")
	}
}

func TestRenderHalfBlock_NilImage(t *testing.T) {
	lines := RenderHalfBlock(nil, 7, 2)
	if len(lines[0]) != 7 || len(lines[1]) != 7 {
		t.Errorf("expected 7-space placeholders for nil image, got line0 len=%d, line1 len=%d", len(lines[0]), len(lines[1]))
	}
}
