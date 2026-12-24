package thumb

import (
	"image"
	"image/draw"
	"math"
)

// rgb is a colour with sRGB components from 0 to 255.
type rgb [3]float32

var toLinear = func() (table [256]float32) {
	for i := range table {
		v := float64(i) / 255
		if v <= 0.04045 {
			table[i] = float32(v / 12.92)
		} else {
			table[i] = float32(math.Pow((v+0.055)/1.055, 2.4))
		}
	}
	return table
}()

// fromLinear is a lookup table because math.Pow per pixel is too slow.
var fromLinear = func() (table [4097]float32) {
	for i := range table {
		v := float64(i) / 4096
		if v <= 0.0031308 {
			table[i] = float32(v * 12.92 * 255)
		} else {
			table[i] = float32((1.055*math.Pow(v, 1/2.4) - 0.055) * 255)
		}
	}
	return table
}()

// toRGBA converts any image to the format the renderers read directly.
func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// resample scales src to w×h pixels, row by row, averaging the area each pixel
// covers. Averaging in linear light keeps fine bright detail, such as text,
// from turning too dark.
func resample(src *image.RGBA, w, h int) []rgb {
	b := src.Bounds()
	out := make([]rgb, w*h)
	for y := range h {
		y0 := y * b.Dy() / h
		y1 := max((y+1)*b.Dy()/h, y0+1)
		for x := range w {
			x0 := x * b.Dx() / w
			x1 := max((x+1)*b.Dx()/w, x0+1)

			var sum rgb
			for sy := y0; sy < y1; sy++ {
				i := src.PixOffset(b.Min.X+x0, b.Min.Y+sy)
				for range x1 - x0 {
					sum[0] += toLinear[src.Pix[i]]
					sum[1] += toLinear[src.Pix[i+1]]
					sum[2] += toLinear[src.Pix[i+2]]
					i += 4
				}
			}
			n := float32((x1 - x0) * (y1 - y0))
			for c := range sum {
				sum[c] = fromLinear[int(min(sum[c]/n, 1)*4096+0.5)]
			}
			out[y*w+x] = sum
		}
	}
	return out
}

// shrink scales an image down to at most maxWidth pixels wide.
func shrink(src *image.RGBA, maxWidth int) *image.RGBA {
	b := src.Bounds()
	if b.Dx() <= maxWidth {
		return src
	}
	w, h := maxWidth, max(b.Dy()*maxWidth/b.Dx(), 1)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, p := range resample(src, w, h) {
		out.Pix[i*4] = uint8(p[0] + 0.5)
		out.Pix[i*4+1] = uint8(p[1] + 0.5)
		out.Pix[i*4+2] = uint8(p[2] + 0.5)
		out.Pix[i*4+3] = 255
	}
	return out
}
