package thumb

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

// RenderHalfBlock converts an image.Image into a multi-line ANSI TrueColor half-block string block.
// cols specifies terminal columns (width), rows specifies terminal lines (height).
// Uses Area-Averaging Box Filtering across pixels to produce crisp, high-clarity color blocks.
func RenderHalfBlock(img image.Image, cols, rows int) []string {
	if img == nil || cols <= 0 || rows <= 0 {
		return makePlaceholder(cols, rows)
	}

	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	if imgWidth <= 0 || imgHeight <= 0 {
		return makePlaceholder(cols, rows)
	}

	subPixelsY := rows * 2
	result := make([]string, rows)

	for r := 0; r < rows; r++ {
		var lineBuilder strings.Builder
		topYIdx := r * 2
		botYIdx := topYIdx + 1

		for c := 0; c < cols; c++ {
			// Area-averaged top sub-pixel
			startX := bounds.Min.X + (c * imgWidth) / cols
			endX := bounds.Min.X + ((c + 1) * imgWidth) / cols
			if endX <= startX {
				endX = startX + 1
			}

			topStartY := bounds.Min.Y + (topYIdx * imgHeight) / subPixelsY
			topEndY := bounds.Min.Y + ((topYIdx + 1) * imgHeight) / subPixelsY
			if topEndY <= topStartY {
				topEndY = topStartY + 1
			}

			tr, tg, tb := sampleBoxAverage(img, startX, endX, topStartY, topEndY)

			// Area-averaged bottom sub-pixel
			botStartY := bounds.Min.Y + (botYIdx * imgHeight) / subPixelsY
			botEndY := bounds.Min.Y + ((botYIdx + 1) * imgHeight) / subPixelsY
			if botEndY <= botStartY {
				botEndY = botStartY + 1
			}

			br, bg, bb := sampleBoxAverage(img, startX, endX, botStartY, botEndY)

			// ▀ (U+2280) upper half block
			// Foreground color = top pixel, Background color = bottom pixel
			ansiCell := fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", tr, tg, tb, br, bg, bb)
			lineBuilder.WriteString(ansiCell)
		}

		// Reset formatting at the end of each line to avoid color bleed
		lineBuilder.WriteString("\x1b[0m")
		result[r] = lineBuilder.String()
	}

	return result
}

// sampleBoxAverage computes the average RGB color of all pixels in the rectangle [startX, endX) x [startY, endY).
func sampleBoxAverage(img image.Image, startX, endX, startY, endY int) (uint8, uint8, uint8) {
	var totalR, totalG, totalB uint64
	var count uint64

	bounds := img.Bounds()
	if startX < bounds.Min.X {
		startX = bounds.Min.X
	}
	if endX > bounds.Max.X {
		endX = bounds.Max.X
	}
	if startY < bounds.Min.Y {
		startY = bounds.Min.Y
	}
	if endY > bounds.Max.Y {
		endY = bounds.Max.Y
	}

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			c := img.At(x, y)
			r, g, b, _ := colorToRGB(c)
			totalR += uint64(r)
			totalG += uint64(g)
			totalB += uint64(b)
			count++
		}
	}

	if count == 0 {
		return 0, 0, 0
	}

	return uint8(totalR / count), uint8(totalG / count), uint8(totalB / count)
}

func colorToRGB(c color.Color) (r, g, b, a uint8) {
	r32, g32, b32, a32 := c.RGBA()
	return uint8(r32 >> 8), uint8(g32 >> 8), uint8(b32 >> 8), uint8(a32 >> 8)
}

func makePlaceholder(cols, rows int) []string {
	res := make([]string, rows)
	space := strings.Repeat(" ", cols)
	for i := 0; i < rows; i++ {
		res[i] = space
	}
	return res
}
