package thumb

import "testing"

func TestSizesUpTo(t *testing.T) {
	for name, want := range map[string]int{"large": 3, "medium": 2, "small": 1, "huge": 0} {
		if got := SizesUpTo(name); len(got) != want {
			t.Errorf("SizesUpTo(%q) = %v, want %d sizes", name, got, want)
		}
	}
}
