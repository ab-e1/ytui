package thumb

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

// RenderHalfBlock converts an image.Image into a 2-line ANSI TrueColor half-block string block.
// cols specifies terminal columns (width), rows specifies terminal lines (height).
// Since each terminal line contains 2 vertical sub-pixels (upper via fg, lower via bg),
// the internal pixel resolution sampled is (cols) x (rows * 2).
func RenderHalfBlock(img image.Image, cols, rows int) [2]string {
	var result [2]string
	if img == nil || cols <= 0 || rows <= 0 {
		placeholder := strings.Repeat(" ", cols)
		return [2]string{placeholder, placeholder}
	}

	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	if imgWidth == 0 || imgHeight == 0 {
		placeholder := strings.Repeat(" ", cols)
		return [2]string{placeholder, placeholder}
	}

	subPixelsY := rows * 2

	for r := 0; r < rows; r++ {
		var lineBuilder strings.Builder
		topYIdx := r * 2
		botYIdx := topYIdx + 1

		for c := 0; c < cols; c++ {
			// Sample top sub-pixel
			srcTopX := bounds.Min.X + (c*imgWidth)/cols
			srcTopY := bounds.Min.Y + (topYIdx*imgHeight)/subPixelsY
			topColor := img.At(srcTopX, srcTopY)
			tr, tg, tb, _ := colorToRGB(topColor)

			// Sample bottom sub-pixel
			srcBotX := bounds.Min.X + (c*imgWidth)/cols
			srcBotY := bounds.Min.Y + (botYIdx*imgHeight)/subPixelsY
			botColor := img.At(srcBotX, srcBotY)
			br, bg, bb, _ := colorToRGB(botColor)

			// ▀ (U+2280) upper half block
			// Foreground color = top pixel, Background color = bottom pixel
			ansiCell := fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", tr, tg, tb, br, bg, bb)
			lineBuilder.WriteString(ansiCell)
		}

		// Reset formatting at the end of each line to avoid color bleed
		lineBuilder.WriteString("\x1b[0m")
		if r < 2 {
			result[r] = lineBuilder.String()
		}
	}

	return result
}

func colorToRGB(c color.Color) (r, g, b, a uint8) {
	r32, g32, b32, a32 := c.RGBA()
	return uint8(r32 >> 8), uint8(g32 >> 8), uint8(b32 >> 8), uint8(a32 >> 8)
}
