package thumb

import (
	"image"
	"image/color"
	"testing"
)

func TestEnhanceImage_ValidImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
		}
	}

	enhanced := EnhanceImage(img)
	if enhanced == nil {
		t.Fatal("expected non-nil enhanced image")
	}

	bounds := enhanced.Bounds()
	if bounds.Dx() != 10 || bounds.Dy() != 10 {
		t.Errorf("expected 10x10 dimensions, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestEnhanceImage_Nil(t *testing.T) {
	if EnhanceImage(nil) != nil {
		t.Error("expected nil for nil input image")
	}
}
