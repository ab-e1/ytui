package history

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestPersistsAndDeduplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "history.json")
	s := open(t, path)
	for _, q := range []string{"a", "b", "a"} {
		must(t, s.AddSearch(q))
	}
	must(t, s.MarkWatched("vid"))

	s = open(t, path)
	if !slices.Equal(s.Searches(), []string{"b", "a"}) || !s.Watched("vid") || s.Watched("other") {
		t.Fatalf("unexpected history: %+v", s.data)
	}
	info, err := os.Stat(path)
	must(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("history should be private, got %v", info.Mode())
	}
}

func TestTwoWindowsKeepEachOthersHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	one, two := open(t, path), open(t, path)
	must(t, one.AddSearch("one"))
	must(t, two.AddSearch("two"))
	if got := open(t, path).Searches(); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("got %v", got)
	}
}

func TestCorruptFileIsSetAside(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	must(t, os.WriteFile(path, []byte("{oops"), 0o600))
	s := open(t, path)
	must(t, s.AddSearch("works"))
	if raw, err := os.ReadFile(path + ".corrupt"); err != nil || string(raw) != "{oops" {
		t.Fatalf("damaged file not kept: %q %v", raw, err)
	}
}

func TestUnreadableFallsBackToMemory(t *testing.T) {
	s, err := Open(t.TempDir()) // a directory can't be read as a file
	if err == nil {
		t.Fatal("expected an error")
	}
	must(t, s.MarkWatched("x"))
	if !s.Watched("x") {
		t.Error("memory fallback should still work")
	}
}

func TestLimits(t *testing.T) {
	s := open(t, "")
	for i := range maxSearches + 5 {
		must(t, s.AddSearch(fmt.Sprint(i)))
	}
	if got := s.Searches(); len(got) != maxSearches || got[0] != "5" {
		t.Errorf("len %d, first %s", len(got), got[0])
	}
	for i := range maxWatched {
		s.data.Watched[fmt.Sprint(i)] = int64(i)
	}
	must(t, s.MarkWatched("new"))
	if len(s.data.Watched) != maxWatched || s.Watched("0") || !s.Watched("new") {
		t.Error("the oldest watched entry should be dropped")
	}
}
