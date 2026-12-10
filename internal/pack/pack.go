// Package pack loads the content pack: the training plan dissolved into
// independent modules (pillars, routine, weeks, songs, review checklist ...).
//
// The server does not interpret most of the pack; it validates its shape and
// serves it to the web app. Reminders only need the weekday rotation and the
// plan dates.
package pack

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

//go:embed data/rhythm-guitar-voice.json
var defaultPack []byte

// Pack is a validated content pack. Raw keeps the original bytes for serving.
type Pack struct {
	Raw  []byte
	ETag string

	ID      string
	Version string
	Weeks   int
	Items   int // review checklist items
}

// Default returns the pack compiled into the binary.
func Default() (*Pack, error) { return parse(defaultPack) }

// Load reads a pack from path, or returns the default one when path is empty.
func Load(path string) (*Pack, error) {
	if path == "" {
		return Default()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read pack: %w", err)
	}
	return parse(raw)
}

type shape struct {
	Schema  int    `json:"schema"`
	ID      string `json:"id"`
	Version string `json:"version"`
	Weeks   []struct {
		N int `json:"n"`
	} `json:"weeks"`
	Rotation []struct {
		Day int `json:"day"`
	} `json:"rotation"`
	Routine struct {
		Standard []struct {
			ID      string `json:"id"`
			Minutes int    `json:"minutes"`
		} `json:"standard"`
	} `json:"routine"`
	Review struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Scale struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"scale"`
		MaxTotal int `json:"maxTotal"`
	} `json:"review"`
	Metronome struct {
		StartPercent   int `json:"startPercent"`
		StepBpm        int `json:"stepBpm"`
		CleanToAdvance int `json:"cleanToAdvance"`
		ErrorsToDrop   int `json:"errorsToDrop"`
		DropBpm        int `json:"dropBpm"`
	} `json:"metronome"`
}

func parse(raw []byte) (*Pack, error) {
	var s shape
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("parse pack: %w", err)
	}
	if err := validate(&s); err != nil {
		return nil, fmt.Errorf("invalid pack: %w", err)
	}
	sum := sha256.Sum256(raw)
	return &Pack{
		Raw:     raw,
		ETag:    `"` + hex.EncodeToString(sum[:8]) + `"`,
		ID:      s.ID,
		Version: s.Version,
		Weeks:   len(s.Weeks),
		Items:   len(s.Review.Items),
	}, nil
}

func validate(s *shape) error {
	if s.Schema != 1 {
		return fmt.Errorf("unsupported schema %d", s.Schema)
	}
	if s.ID == "" {
		return errors.New("missing id")
	}
	if len(s.Weeks) == 0 {
		return errors.New("no weeks")
	}
	for i, w := range s.Weeks {
		if w.N != i+1 {
			return fmt.Errorf("weeks must be numbered 1..n in order (found %d at position %d)", w.N, i+1)
		}
	}
	if len(s.Rotation) != 7 {
		return fmt.Errorf("rotation must have 7 days, has %d", len(s.Rotation))
	}
	for i, r := range s.Rotation {
		if r.Day != i+1 {
			return fmt.Errorf("rotation day %d out of order", r.Day)
		}
	}
	if len(s.Routine.Standard) == 0 {
		return errors.New("empty routine")
	}
	for _, b := range s.Routine.Standard {
		if b.ID == "" || b.Minutes <= 0 {
			return fmt.Errorf("routine block %q needs an id and positive minutes", b.ID)
		}
	}
	if len(s.Review.Items) == 0 {
		return errors.New("no review items")
	}
	if s.Review.Scale.Min >= s.Review.Scale.Max {
		return errors.New("bad review scale")
	}
	if s.Review.MaxTotal != len(s.Review.Items)*s.Review.Scale.Max {
		return fmt.Errorf("review maxTotal %d does not match %d items x %d", s.Review.MaxTotal, len(s.Review.Items), s.Review.Scale.Max)
	}
	m := s.Metronome
	if m.StartPercent <= 0 || m.StartPercent > 100 || m.StepBpm <= 0 || m.CleanToAdvance <= 0 || m.ErrorsToDrop <= 0 || m.DropBpm <= 0 {
		return errors.New("bad metronome rules")
	}
	return nil
}

// ReviewItemIDs returns the valid review item ids and the score range.
func (p *Pack) ReviewItemIDs() (ids map[string]bool, min, max int) {
	var s shape
	_ = json.Unmarshal(p.Raw, &s)
	ids = map[string]bool{}
	for _, it := range s.Review.Items {
		ids[it.ID] = true
	}
	return ids, s.Review.Scale.Min, s.Review.Scale.Max
}
