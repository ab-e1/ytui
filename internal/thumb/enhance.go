package thumb

import (
	"image"
	"image/color"
	"math"
)

// EnhanceImage applies contrast boosting (+35%), color saturation enhancement (+30%),
// and edge sharpening to prepare photographic images for crisp character rendering.
func EnhanceImage(src image.Image) image.Image {
	if src == nil {
		return nil
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return src
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))

	// Step 1: Contrast + Saturation Filter
	contrast := 1.35
	saturation := 1.30

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r32, g32, b32, a32 := src.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			r := float64(r32 >> 8)
			g := float64(g32 >> 8)
			b := float64(b32 >> 8)

			// Contrast adjustment around midpoint 128
			r = 128.0 + contrast*(r-128.0)
			g = 128.0 + contrast*(g-128.0)
			b = 128.0 + contrast*(b-128.0)

			// Saturation adjustment around relative luminance L
			l := 0.299*r + 0.587*g + 0.114*b
			r = l + saturation*(r-l)
			g = l + saturation*(g-l)
			b = l + saturation*(b-l)

			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampUint8(r),
				G: clampUint8(g),
				B: clampUint8(b),
				A: uint8(a32 >> 8),
			})
		}
	}

	return sharpenImage(dst)
}

// sharpenImage applies a 3x3 Laplacian edge-sharpening kernel to boost subject outlines.
func sharpenImage(src *image.NRGBA) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	dst := image.NewNRGBA(bounds)

	// Sharpening kernel weights:
	//  0 -1  0
	// -1  5 -1
	//  0 -1  0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || x == w-1 || y == 0 || y == h-1 {
				dst.SetNRGBA(x, y, src.NRGBAAt(x, y))
				continue
			}

			center := src.NRGBAAt(x, y)
			up := src.NRGBAAt(x, y-1)
			down := src.NRGBAAt(x, y+1)
			left := src.NRGBAAt(x-1, y)
			right := src.NRGBAAt(x+1, y)

			sr := 5.0*float64(center.R) - float64(up.R) - float64(down.R) - float64(left.R) - float64(right.R)
			sg := 5.0*float64(center.G) - float64(up.G) - float64(down.G) - float64(left.G) - float64(right.G)
			sb := 5.0*float64(center.B) - float64(up.B) - float64(down.B) - float64(left.B) - float64(right.B)

			dst.SetNRGBA(x, y, color.NRGBA{
				R: clampUint8(sr),
				G: clampUint8(sg),
				B: clampUint8(sb),
				A: center.A,
			})
		}
	}

	return dst
}

func clampUint8(val float64) uint8 {
	if val < 0 {
		return 0
	}
	if val > 255 {
		return 255
	}
	return uint8(math.Round(val))
}
