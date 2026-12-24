// Package history remembers past searches and watched videos in a local file.
package history

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	maxSearches = 200
	maxWatched  = 5000
)

type data struct {
	Searches []string         `json:"searches"` // oldest first
	Watched  map[string]int64 `json:"watched"`  // video ID to Unix time
}

// Store holds the history. With an empty path it lives in memory only.
type Store struct {
	path string
	data data
}

// DefaultPath is where history is kept unless told otherwise.
func DefaultPath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) { // unset, or invalid per the XDG spec
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "ytui", "history.json"), nil
}

// Open loads the history at path. The returned Store is always usable: if the
// file can't be read, it falls back to memory only and reports why.
func Open(path string) (*Store, error) {
	s := &Store{path: path, data: data{Watched: map[string]int64{}}}
	if err := s.reload(); err != nil {
		s.path = ""
		return s, err
	}
	return s, nil
}

// Searches returns past queries, oldest first.
func (s *Store) Searches() []string { return s.data.Searches }

// Watched reports whether a video has been played before.
func (s *Store) Watched(id string) bool {
	_, ok := s.data.Watched[id]
	return ok
}

// AddSearch records a query, moving a repeated one to the end.
func (s *Store) AddSearch(query string) error {
	return s.update(func(d *data) {
		d.Searches = slices.DeleteFunc(d.Searches, func(q string) bool { return q == query })
		d.Searches = append(d.Searches, query)
		if extra := len(d.Searches) - maxSearches; extra > 0 {
			d.Searches = slices.Delete(d.Searches, 0, extra)
		}
	})
}

// MarkWatched records that a video was played.
func (s *Store) MarkWatched(id string) error {
	return s.update(func(d *data) {
		d.Watched[id] = time.Now().Unix()
		for len(d.Watched) > maxWatched {
			oldest := id
			for k, t := range d.Watched {
				if t < d.Watched[oldest] {
					oldest = k
				}
			}
			delete(d.Watched, oldest)
		}
	})
}

// update applies a change on top of what is on disk now, so that several
// running copies of ytui don't erase each other's history.
func (s *Store) update(change func(*data)) error {
	err := s.reload()
	change(&s.data)
	if err != nil || s.path == "" {
		return err
	}
	return s.save()
}

func (s *Store) reload() error {
	if s.path == "" {
		return nil
	}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var d data
	if json.Unmarshal(raw, &d) != nil {
		// Set the damaged file aside instead of overwriting it.
		return os.Rename(s.path, s.path+".corrupt")
	}
	if d.Watched == nil {
		d.Watched = map[string]int64{}
	}
	s.data = d
	return nil
}

func (s *Store) save() error {
	raw, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Write a temporary file (mode 0600) and rename it, so a crash can't leave
	// a half-written history behind.
	tmp, err := os.CreateTemp(dir, "history-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
