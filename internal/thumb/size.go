package thumb

// Size is a thumbnail size in terminal cells. A cell is about twice as tall as
// it is wide, so 16:9 images need roughly 32:9 cells.
type Size struct{ Cols, Rows int }

var sizes = []struct {
	name string
	size Size
}{
	{"large", Size{48, 14}},
	{"medium", Size{32, 9}},
	{"small", Size{24, 7}},
}

// SizesUpTo returns the named size followed by every smaller one, so callers
// can fall back when space is tight. It returns nil for an unknown name.
func SizesUpTo(name string) []Size {
	var out []Size
	for _, s := range sizes {
		if s.name == name || out != nil {
			out = append(out, s.size)
		}
	}
	return out
}
