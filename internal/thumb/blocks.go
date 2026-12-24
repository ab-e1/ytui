package thumb

import (
	"image"
	"strconv"
	"strings"
)

// Each cell is compared with the glyphs on a grid of this many points a side.
const grid = 8

type glyph struct {
	char string
	mask [grid * grid]bool // the points drawn in the foreground colour
}

// glyphs are block characters that practically every font and terminal has.
// Swapping the two colours covers their inverses, such as ▀ and ▞.
var glyphs = func() []glyph {
	var out []glyph
	add := func(char string, foreground func(x, y int) bool) {
		g := glyph{char: char}
		for i := range g.mask {
			g.mask[i] = foreground(i%grid, i/grid)
		}
		out = append(out, g)
	}

	const half = grid / 2
	add("▄", func(x, y int) bool { return y >= half }) // first, so it wins ties
	add("▌", func(x, y int) bool { return x < half })
	add("▘", func(x, y int) bool { return x < half && y < half })
	add("▝", func(x, y int) bool { return x >= half && y < half })
	add("▖", func(x, y int) bool { return x < half && y >= half })
	add("▗", func(x, y int) bool { return x >= half && y >= half })
	add("▚", func(x, y int) bool { return (x < half) == (y < half) })
	for i, char := range []string{"▁", "▂", "▃", "", "▅", "▆", "▇"} {
		if char != "" {
			add(char, func(x, y int) bool { return y >= grid-1-i })
		}
	}
	for i, char := range []string{"▏", "▎", "▍", "", "▋", "▊", "▉"} {
		if char != "" {
			add(char, func(x, y int) bool { return x <= i })
		}
	}
	return out
}()

// Blocks draws an image with coloured block characters, one string per row.
// Every cell gets the character and two colours closest to the picture.
func Blocks(img image.Image, size Size) []string {
	if img == nil || img.Bounds().Empty() || size.Cols <= 0 || size.Rows <= 0 {
		return nil
	}
	width := size.Cols * grid
	pixels := resample(toRGBA(img), width, size.Rows*grid)

	lines := make([]string, size.Rows)
	var cell [grid * grid]rgb
	for row := range lines {
		var b strings.Builder
		var lastFg, lastBg [3]uint8
		for col := range size.Cols {
			for y := range grid {
				start := (row*grid+y)*width + col*grid
				copy(cell[y*grid:], pixels[start:start+grid])
			}
			char, fg, bg := matchCell(&cell)
			if col == 0 || fg != lastFg {
				writeColor(&b, "38", fg)
			}
			if col == 0 || bg != lastBg {
				writeColor(&b, "48", bg)
			}
			lastFg, lastBg = fg, bg
			b.WriteString(char)
		}
		b.WriteString("\x1b[0m")
		lines[row] = b.String()
	}
	return lines
}

// matchCell finds the glyph whose two areas, each filled with its average
// colour, have the least squared error. That is the glyph with the largest
// sum of |total|²/count over both areas, as the rest of the error is constant.
func matchCell(cell *[grid * grid]rgb) (char string, fg, bg [3]uint8) {
	var total rgb
	for _, p := range cell {
		for c := range total {
			total[c] += p[c]
		}
	}

	best := float32(-1)
	for i := range glyphs {
		var sum rgb
		n := float32(0)
		for j, on := range glyphs[i].mask {
			if on {
				p := &cell[j]
				sum[0] += p[0]
				sum[1] += p[1]
				sum[2] += p[2]
				n++
			}
		}
		rest := grid*grid - n
		score := float32(0)
		for c := range sum {
			other := total[c] - sum[c]
			score += sum[c]*sum[c]/n + other*other/rest
		}
		// Rounding noise must not pick odd glyphs in flat areas.
		if score > best*1.00001 {
			best, char = score, glyphs[i].char
			for c := range sum {
				fg[c] = uint8(sum[c]/n + 0.5)
				bg[c] = uint8((total[c]-sum[c])/rest + 0.5)
			}
		}
	}
	return char, fg, bg
}

func writeColor(b *strings.Builder, layer string, c [3]uint8) {
	b.WriteString("\x1b[" + layer + ";2")
	for _, v := range c {
		b.WriteString(";" + strconv.Itoa(int(v)))
	}
	b.WriteByte('m')
}
