package thumb

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

// Quadrant symbols matching 4-bit sub-pixel mask:
// Bit 3: Top-Left, Bit 2: Top-Right, Bit 1: Bot-Left, Bit 0: Bot-Right
var quadrantSymbols = [16]rune{
	' ', // 0000
	'▗', // 0001
	'▖', // 0010
	'▄', // 0011
	'▝', // 0100
	'▐', // 0101
	'▞', // 0110
	'▟', // 0111
	'▘', // 1000
	'▚', // 1001
	'▌', // 1010
	'▙', // 1011
	'▀', // 1100
	'▜', // 1101
	'▛', // 1110
	'█', // 1111
}

// RenderQuadrant processes an image through the preprocessor enhancement pipeline
// and converts it into a 4-subpixel (2x2 matrix per cell) ANSI TrueColor Quadrant string block.
func RenderQuadrant(src image.Image, cols, rows int) []string {
	if src == nil || cols <= 0 || rows <= 0 {
		return makePlaceholder(cols, rows)
	}

	// Step 1: Pre-process contrast, saturation, and sharpening
	img := EnhanceImage(src)

	bounds := img.Bounds()
	imgW, imgH := bounds.Dx(), bounds.Dy()
	if imgW <= 0 || imgH <= 0 {
		return makePlaceholder(cols, rows)
	}

	subW := cols * 2
	subH := rows * 2
	result := make([]string, rows)

	for r := 0; r < rows; r++ {
		var lineBuilder strings.Builder

		for c := 0; c < cols; c++ {
			// Calculate sub-pixel coordinates
			x0 := bounds.Min.X + (c*2*imgW)/subW
			x1 := bounds.Min.X + ((c*2+1)*imgW)/subW
			y0 := bounds.Min.Y + (r*2*imgH)/subH
			y1 := bounds.Min.Y + ((r*2+1)*imgH)/subH

			c0 := img.At(x0, y0) // Top-Left
			c1 := img.At(x1, y0) // Top-Right
			c2 := img.At(x0, y1) // Bot-Left
			c3 := img.At(x1, y1) // Bot-Right

			l0 := luminance(c0)
			l1 := luminance(c1)
			l2 := luminance(c2)
			l3 := luminance(c3)

			avgL := (l0 + l1 + l2 + l3) / 4.0

			var mask int
			var fgR, fgG, fgB, fgCount uint64
			var bgR, bgG, bgB, bgCount uint64

			pixels := []struct {
				col  color.Color
				lum  float64
				bit  int
			}{
				{c0, l0, 8}, // Top-Left (bit 3)
				{c1, l1, 4}, // Top-Right (bit 2)
				{c2, l2, 2}, // Bot-Left (bit 1)
				{c3, l3, 1}, // Bot-Right (bit 0)
			}

			for _, p := range pixels {
				r8, g8, b8, _ := colorToRGB(p.col)
				if p.lum >= avgL {
					mask |= p.bit
					fgR += uint64(r8)
					fgG += uint64(g8)
					fgB += uint64(b8)
					fgCount++
				} else {
					bgR += uint64(r8)
					bgG += uint64(g8)
					bgB += uint64(b8)
					bgCount++
				}
			}

			var fgRed, fgGreen, fgBlue uint8
			var bgRed, bgGreen, bgBlue uint8

			if fgCount > 0 {
				fgRed = uint8(fgR / fgCount)
				fgGreen = uint8(fgG / fgCount)
				fgBlue = uint8(fgB / fgCount)
			}
			if bgCount > 0 {
				bgRed = uint8(bgR / bgCount)
				bgGreen = uint8(bgG / bgCount)
				bgBlue = uint8(bgB / bgCount)
			} else {
				bgRed, bgGreen, bgBlue = fgRed, fgGreen, fgBlue
			}

			symbol := quadrantSymbols[mask]
			ansiCell := fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm%c", fgRed, fgGreen, fgBlue, bgRed, bgGreen, bgBlue, symbol)
			lineBuilder.WriteString(ansiCell)
		}

		lineBuilder.WriteString("\x1b[0m")
		result[r] = lineBuilder.String()
	}

	return result
}

func luminance(c color.Color) float64 {
	r, g, b, _ := colorToRGB(c)
	return 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
}
