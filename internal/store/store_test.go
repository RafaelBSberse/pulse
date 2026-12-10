package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(d *Data) error {
		d.Logs = append(d.Logs, PracticeLog{ID: "a", Date: "2026-01-02", DurationSec: 600})
		d.Songs["s01"] = Song{Title: "x", Stage: 3, BPM: 120}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s2.View(func(d *Data) {
		if len(d.Logs) != 1 || d.Logs[0].ID != "a" || d.Songs["s01"].Stage != 3 {
			t.Fatalf("state lost: %+v", d)
		}
	})
}

func TestFailedUpdateLeavesStateUntouched(t *testing.T) {
	s, _ := Open(t.TempDir())
	_ = s.Update(func(d *Data) error { d.Logs = append(d.Logs, PracticeLog{ID: "keep"}); return nil })
	boom := errors.New("boom")
	err := s.Update(func(d *Data) error {
		d.Logs = append(d.Logs, PracticeLog{ID: "lost"})
		d.Songs["x"] = Song{Title: "z"}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	s.View(func(d *Data) {
		if len(d.Logs) != 1 || d.Logs[0].ID != "keep" || len(d.Songs) != 0 {
			t.Fatalf("partial update leaked: %+v", d)
		}
	})
}

func TestFilePermissionsAndNoTempLeftovers(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_ = s.Update(func(d *Data) error { return nil })
	info, err := os.Stat(filepath.Join(dir, "pulso.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, want 0600", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("leftover files: %v", entries)
	}
}

func TestCorruptFileIsAnErrorNotDataLoss(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pulso.json")
	_ = os.WriteFile(path, []byte("{not json"), 0o600)
	if _, err := Open(dir); err == nil {
		t.Fatal("expected error for corrupt state")
	}
	if b, _ := os.ReadFile(path); string(b) != "{not json" {
		t.Fatal("corrupt file was overwritten")
	}
}

func TestOldFileWithMissingMapsIsNormalized(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "pulso.json"), []byte(`{"version":1}`), 0o600)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(d *Data) error { d.Songs["s01"] = Song{Title: "y", Stage: 1}; return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestLegacySongsWithoutTitleAreDropped(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "pulso.json"), []byte(`{"version":1,"songs":{"s01":{"bpm":120,"stage":2},"mine":{"title":"Kept","stage":1}}}`), 0o600)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.View(func(d *Data) {
		if _, ok := d.Songs["s01"]; ok || d.Songs["mine"].Title != "Kept" {
			t.Fatalf("songs: %+v", d.Songs)
		}
	})
}
