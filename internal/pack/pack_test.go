package pack

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDefaultPackIsValid(t *testing.T) {
	p, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if p.Weeks != 12 || p.Items != 9 {
		t.Fatalf("unexpected pack shape: weeks=%d items=%d", p.Weeks, p.Items)
	}
	if strings.Contains(string(p.Raw), `"songs"`) {
		t.Fatal("the pack must not ship a setlist: songs are entered by the user")
	}
	ids, min, max := p.ReviewItemIDs()
	if len(ids) != 9 || min != 1 || max != 5 {
		t.Fatalf("review: %d items, scale %d-%d", len(ids), min, max)
	}
	if !strings.HasPrefix(p.ETag, `"`) {
		t.Fatal("etag format")
	}
}

func mutate(t *testing.T, f func(m map[string]any)) error {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(defaultPack, &m); err != nil {
		t.Fatal(err)
	}
	f(m)
	raw, _ := json.Marshal(m)
	_, err := parse(raw)
	return err
}

func TestValidationRejectsBrokenPacks(t *testing.T) {
	cases := map[string]func(m map[string]any){
		"schema":     func(m map[string]any) { m["schema"] = 2 },
		"no weeks":   func(m map[string]any) { m["weeks"] = []any{} },
		"week order": func(m map[string]any) { w := m["weeks"].([]any); w[0], w[1] = w[1], w[0] },
		"rotation":   func(m map[string]any) { m["rotation"] = m["rotation"].([]any)[:6] },
		"max total":  func(m map[string]any) { m["review"].(map[string]any)["maxTotal"] = 44 },
		"metronome":  func(m map[string]any) { m["metronome"].(map[string]any)["stepBpm"] = 0 },
	}
	for name, f := range cases {
		if err := mutate(t, f); err == nil {
			t.Errorf("%s: expected a validation error", name)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/pack.json"); err == nil {
		t.Fatal("expected error")
	}
}
