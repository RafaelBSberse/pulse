package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store is a mutex-guarded in-memory copy of Data backed by one JSON file.
type Store struct {
	mu   sync.RWMutex
	path string
	data *Data
}

// Open loads (or creates) the state file inside dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	s := &Store{path: filepath.Join(dir, "pulso.json")}
	raw, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		s.data = newData()
		if err := s.persist(s.data); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, fmt.Errorf("read state: %w", err)
	default:
		d := newData()
		if err := json.Unmarshal(raw, d); err != nil {
			return nil, fmt.Errorf("parse %s: %w", s.path, err)
		}
		normalize(d)
		s.data = d
	}
	return s, nil
}

// normalize makes sure maps and slices that handlers write into are not nil.
func normalize(d *Data) {
	if d.Songs == nil {
		d.Songs = map[string]Song{}
	}
	for id, sg := range d.Songs { // entries from before songs were user-entered have no title
		if sg.Title == "" {
			delete(d.Songs, id)
		}
	}
	if d.Weeks == nil {
		d.Weeks = map[string]WeekProgress{}
	}
	if d.ExerciseBPMs == nil {
		d.ExerciseBPMs = map[string]BPMRecord{}
	}
	if d.RemindersLog == nil {
		d.RemindersLog = map[string]time.Time{}
	}
	if d.Logs == nil {
		d.Logs = []PracticeLog{}
	}
	if d.Reviews == nil {
		d.Reviews = []Review{}
	}
}

// View runs fn with a read lock. fn must not retain or modify d.
func (s *Store) View(fn func(d *Data)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.data)
}

// Update applies fn to a copy of the state and, if fn succeeds, writes the
// copy to disk and swaps it in. A failing fn leaves the state untouched.
func (s *Store) Update(fn func(d *Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp, err := clone(s.data)
	if err != nil {
		return err
	}
	if err := fn(cp); err != nil {
		return err
	}
	normalize(cp)
	if err := s.persist(cp); err != nil {
		return err
	}
	s.data = cp
	return nil
}

func clone(d *Data) (*Data, error) {
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	out := newData()
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	normalize(out)
	return out, nil
}

// persist writes atomically: temp file, fsync, rename.
func (s *Store) persist(d *Data) error {
	raw, err := json.MarshalIndent(d, "", " ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".pulso-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, s.path)
}
