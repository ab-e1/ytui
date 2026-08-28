package thumb

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderQuadrant_SyntheticGrid(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})   // top-left red
	img.Set(1, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})   // top-right green
	img.Set(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})   // bot-left blue
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 0, A: 255}) // bot-right yellow

	lines := RenderQuadrant(img, 2, 2)

	if len(lines) != 2 {
		t.Fatalf("expected 2 output lines, got %d", len(lines))
	}
	if len(lines[0]) == 0 {
		t.Fatal("expected non-empty output for line 0")
	}
}

func TestRenderQuadrant_Nil(t *testing.T) {
	lines := RenderQuadrant(nil, 32, 10)
	if len(lines) != 10 {
		t.Fatalf("expected 10 lines for nil image, got %d", len(lines))
	}
	if len(lines[0]) != 32 {
		t.Errorf("expected 32-space placeholder for nil image")
	}
}
