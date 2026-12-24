package thumb

import "fmt"

// Size is a thumbnail size in terminal cells.
type Size struct{ Cols, Rows int }

// A cell is about twice as tall as it is wide, so 16:9 images are 32:9 cells.
const (
	aspectCols = 32
	aspectRows = 9
	minCols    = 16 // smaller thumbnails are unrecognisable
)

// ParseMaxCols returns the widest thumbnail that the -t flag allows.
func ParseMaxCols(name string) (int, error) {
	switch name {
	case "auto":
		return 100, nil
	case "large":
		return 48, nil
	case "medium":
		return 32, nil
	case "small":
		return 24, nil
	case "off":
		return 0, nil
	}
	return 0, fmt.Errorf("thumbnail size must be auto, small, medium, large or off, got '%s'", name)
}

// FitImage returns the largest size within the given cells that keeps the
// shape of a width×height picture.
func FitImage(width, height, cols, rows int) Size {
	if width < 1 || height < 1 || cols < 1 || rows < 1 {
		return Size{}
	}
	if fit := rows * 2 * width / height; fit < cols {
		return Size{max(fit, 1), rows}
	}
	return Size{cols, min(max((cols*height+width)/(2*width), 1), rows)}
}

// Fit returns the largest 16:9 size within the given cells, or a zero Size if
// nothing useful fits.
func Fit(cols, rows int) Size {
	cols = min(cols, rows*aspectCols/aspectRows)
	if cols < minCols {
		return Size{}
	}
	return Size{cols, min((cols*aspectRows+aspectCols/2)/aspectCols, rows)}
}
