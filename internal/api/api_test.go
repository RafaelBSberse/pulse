package api

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pulso/internal/auth"
	"pulso/internal/pack"
	"pulso/internal/push"
	"pulso/internal/store"
)

type fakePusher struct {
	n   int
	err error
}

func (f *fakePusher) Notify(context.Context, push.Message) (int, error) { return f.n, f.err }

type client struct {
	t       *testing.T
	srv     *Server
	cookies []*http.Cookie
}

func newClient(t *testing.T) *client {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pk, err := pack.Default()
	if err != nil {
		t.Fatal(err)
	}
	srv := New(Config{
		Store: st, Pack: pk, Notifier: &fakePusher{n: 1},
		Now: func() time.Time { return time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC) },
		Hash: func(p string) (string, error) { // fast hash for tests
			if len(p) < auth.MinPasswordLen {
				return "", errors.New("password too short")
			}
			return auth.HashPasswordCost(p, 1000)
		},
	})
	return &client{t: t, srv: srv}
}

func (c *client) do(method, path string, body any, hdr ...string) *httptest.ResponseRecorder {
	c.t.Helper()
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		raw, _ := json.Marshal(b)
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if method != "GET" {
		req.Header.Set("X-Pulso", "1")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i+1] == "" {
			req.Header.Del(hdr[i])
		} else {
			req.Header.Set(hdr[i], hdr[i+1])
		}
	}
	for _, ck := range c.cookies {
		req.AddCookie(ck)
	}
	rec := httptest.NewRecorder()
	c.srv.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		c.cookies = replaceCookie(c.cookies, ck)
	}
	return rec
}

func replaceCookie(list []*http.Cookie, c *http.Cookie) []*http.Cookie {
	out := list[:0]
	for _, x := range list {
		if x.Name != c.Name {
			out = append(out, x)
		}
	}
	if c.Value != "" && (c.Expires.IsZero() || c.Expires.After(time.Unix(1, 0))) {
		out = append(out, c)
	}
	return out
}

func (c *client) login() {
	c.t.Helper()
	if r := c.do("POST", "/api/setup", map[string]string{"name": "Ana", "password": "supersecret1"}); r.Code != 201 {
		c.t.Fatalf("setup: %d %s", r.Code, r.Body)
	}
}

func decodeBody[T any](t *testing.T, r *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", r.Body.String(), err)
	}
	return v
}

// ---- auth ----------------------------------------------------------------

func TestSetupLoginLogoutFlow(t *testing.T) {
	c := newClient(t)
	st := decodeBody[map[string]any](t, c.do("GET", "/api/status", nil))
	if st["setup"] != false || st["authenticated"] != false {
		t.Fatalf("fresh status: %v", st)
	}
	if r := c.do("GET", "/api/state", nil); r.Code != 401 {
		t.Fatalf("unauthenticated state: %d", r.Code)
	}
	if r := c.do("POST", "/api/setup", map[string]string{"password": "short"}); r.Code != 400 {
		t.Fatalf("weak password accepted: %d", r.Code)
	}
	c.login()
	if r := c.do("POST", "/api/setup", map[string]string{"password": "anotherpass1"}); r.Code != 409 {
		t.Fatalf("second setup must fail: %d", r.Code)
	}
	if r := c.do("GET", "/api/state", nil); r.Code != 200 {
		t.Fatalf("state after setup: %d", r.Code)
	}
	if r := c.do("POST", "/api/logout", nil); r.Code != 200 {
		t.Fatal("logout")
	}
	if r := c.do("GET", "/api/state", nil); r.Code != 401 {
		t.Fatal("still authenticated after logout")
	}
	if r := c.do("POST", "/api/login", map[string]string{"password": "wrong-password"}); r.Code != 401 {
		t.Fatalf("wrong password: %d", r.Code)
	}
	if r := c.do("POST", "/api/login", map[string]string{"password": "supersecret1"}); r.Code != 200 {
		t.Fatalf("login: %d", r.Code)
	}
	if r := c.do("GET", "/api/state", nil); r.Code != 200 {
		t.Fatal("not authenticated after login")
	}
}

func TestSessionCookieFlags(t *testing.T) {
	c := newClient(t)
	r := c.do("POST", "/api/setup", map[string]string{"password": "supersecret1"}, "X-Forwarded-Proto", "https")
	ck := r.Result().Cookies()[0]
	if !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode {
		t.Fatal("cookie must be HttpOnly + SameSite=Lax")
	}
	if ck.Secure {
		t.Fatal("X-Forwarded-Proto must be ignored unless TrustProxy is on")
	}
	c.srv.cfg.TrustProxy = true
	c2 := &client{t: t, srv: c.srv}
	r = c2.do("POST", "/api/login", map[string]string{"password": "supersecret1"}, "X-Forwarded-Proto", "https")
	if ck := r.Result().Cookies()[0]; !ck.Secure {
		t.Fatal("cookie should be Secure behind an https proxy")
	}
}

func TestExpiredSessionIsRejected(t *testing.T) {
	c := newClient(t)
	c.login()
	c.srv.cfg.Now = func() time.Time { return time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC).Add(auth.SessionTTL + time.Hour) }
	if r := c.do("GET", "/api/state", nil); r.Code != 401 {
		t.Fatalf("expired session accepted: %d", r.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	c := newClient(t)
	c.login()
	c.do("POST", "/api/logout", nil)
	for i := 0; i < 5; i++ {
		if r := c.do("POST", "/api/login", map[string]string{"password": "bad-password"}); r.Code != 401 {
			t.Fatalf("attempt %d: %d", i, r.Code)
		}
	}
	if r := c.do("POST", "/api/login", map[string]string{"password": "supersecret1"}); r.Code != 429 {
		t.Fatalf("correct password must also be throttled after the limit: %d", r.Code)
	}
}

func TestCSRFHeaderRequired(t *testing.T) {
	c := newClient(t)
	c.login()
	if r := c.do("POST", "/api/logs", map[string]any{"date": "2026-03-04", "durationSec": 60}, "X-Pulso", ""); r.Code != 403 {
		t.Fatalf("write without X-Pulso: %d", r.Code)
	}
	if r := c.do("DELETE", "/api/logs/x", nil, "X-Pulso", ""); r.Code != 403 {
		t.Fatalf("delete without X-Pulso: %d", r.Code)
	}
}

func TestChangePasswordSignsOutOtherDevices(t *testing.T) {
	a := newClient(t)
	a.login()
	b := &client{t: t, srv: a.srv}
	if r := b.do("POST", "/api/login", map[string]string{"password": "supersecret1"}); r.Code != 200 {
		t.Fatal("second device login")
	}
	if r := a.do("POST", "/api/password", map[string]string{"current": "nope-nope", "new": "brandnewpass1"}); r.Code != 401 {
		t.Fatalf("wrong current password: %d", r.Code)
	}
	if r := a.do("POST", "/api/password", map[string]string{"current": "supersecret1", "new": "brandnewpass1"}); r.Code != 200 {
		t.Fatalf("change: %d %s", r.Code, r.Body)
	}
	if r := a.do("GET", "/api/state", nil); r.Code != 200 {
		t.Fatal("current device must stay signed in")
	}
	if r := b.do("GET", "/api/state", nil); r.Code != 401 {
		t.Fatal("other device must be signed out")
	}
	c := &client{t: t, srv: a.srv}
	if r := c.do("POST", "/api/login", map[string]string{"password": "brandnewpass1"}); r.Code != 200 {
		t.Fatal("login with new password")
	}
}

func TestSecurityHeaders(t *testing.T) {
	c := newClient(t)
	r := c.do("GET", "/api/health", nil)
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options"} {
		if r.Header().Get(h) == "" {
			t.Errorf("missing %s", h)
		}
	}
	if r.Header().Get("Cache-Control") != "no-store" {
		t.Error("API responses must not be cached")
	}
}

// ---- data ----------------------------------------------------------------

func TestPackServedWithETag(t *testing.T) {
	c := newClient(t)
	c.login()
	r := c.do("GET", "/api/pack", nil)
	if r.Code != 200 || r.Header().Get("ETag") == "" {
		t.Fatalf("pack: %d", r.Code)
	}
	p := decodeBody[map[string]any](t, r)
	if p["id"] != "rhythm-guitar-voice" {
		t.Fatalf("pack id %v", p["id"])
	}
	if r2 := c.do("GET", "/api/pack", nil, "If-None-Match", r.Header().Get("ETag")); r2.Code != 304 {
		t.Fatalf("etag: %d", r2.Code)
	}
}

func TestLogsUpsertAndDelete(t *testing.T) {
	c := newClient(t)
	c.login()
	body := map[string]any{"id": "log-1", "date": "2026-03-04", "durationSec": 1800, "week": 2, "day": 3, "blocksDone": []string{"warmup", "technique"}}
	if r := c.do("POST", "/api/logs", body); r.Code != 200 {
		t.Fatalf("create: %d %s", r.Code, r.Body)
	}
	body["durationSec"] = 2400 // an offline retry with updated data must not duplicate
	c.do("POST", "/api/logs", body)
	st := decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if len(st.Logs) != 1 || st.Logs[0].DurationSec != 2400 {
		t.Fatalf("upsert broken: %+v", st.Logs)
	}
	c.do("DELETE", "/api/logs/log-1", nil)
	c.do("DELETE", "/api/logs/log-1", nil) // idempotent
	st = decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if len(st.Logs) != 0 {
		t.Fatal("not deleted")
	}
}

func TestLogValidation(t *testing.T) {
	c := newClient(t)
	c.login()
	bad := []map[string]any{
		{"date": "04/03/2026", "durationSec": 60},
		{"date": "2026-02-30", "durationSec": 60},
		{"date": "2026-03-04", "durationSec": -1},
		{"date": "2026-03-04", "durationSec": 99999},
		{"id": "../etc", "date": "2026-03-04", "durationSec": 60},
		{"date": "2026-03-04", "durationSec": 60, "voiceScore": 11},
		{"date": "2026-03-04", "durationSec": 60, "bpms": map[string]int{"x": 5}},
		{"date": "2026-03-04", "durationSec": 60, "notes": strings.Repeat("a", maxNotes+1)},
		{"date": "2026-03-04", "durationSec": 60, "surprise": true}, // unknown field
	}
	for i, b := range bad {
		if r := c.do("POST", "/api/logs", b); r.Code != 400 {
			t.Errorf("case %d accepted (%d): %v", i, r.Code, b)
		}
	}
	if r := c.do("POST", "/api/logs", "{not json"); r.Code != 400 {
		t.Error("garbage accepted")
	}
	if r := c.do("POST", "/api/logs", `{"date":"2026-03-04","durationSec":60} {"x":1}`); r.Code != 400 {
		t.Error("trailing data accepted")
	}
}

func TestSettingsValidationAndPersistence(t *testing.T) {
	c := newClient(t)
	c.login()
	good := store.DefaultSettings()
	good.Timezone = "America/Sao_Paulo"
	good.PlanStart = "2026-03-02"
	good.Reminders.Times = []string{"21:30", "08:00"}
	good.Reminders.Days = []int{5, 1}
	good.Reminders.WebhookURL = "https://ntfy.sh/my-topic"
	r := c.do("PUT", "/api/settings", good)
	if r.Code != 200 {
		t.Fatalf("good settings: %d %s", r.Code, r.Body)
	}
	got := decodeBody[store.Settings](t, r)
	if got.Reminders.Times[0] != "08:00" || got.Reminders.Days[0] != 1 {
		t.Fatalf("not normalized: %+v", got.Reminders)
	}
	mut := map[string]func(s *store.Settings){
		"lang":    func(s *store.Settings) { s.Language = "fr" },
		"tz":      func(s *store.Settings) { s.Timezone = "Mars/Olympus" },
		"start":   func(s *store.Settings) { s.PlanStart = "soon" },
		"time":    func(s *store.Settings) { s.Reminders.Times = []string{"25:00"} },
		"duptime": func(s *store.Settings) { s.Reminders.Times = []string{"08:00", "08:00"} },
		"day":     func(s *store.Settings) { s.Reminders.Days = []int{0} },
		"hook":    func(s *store.Settings) { s.Reminders.WebhookURL = "file:///etc/passwd" },
		"click":   func(s *store.Settings) { s.Metronome.ClickMode = "loud" },
		"beats":   func(s *store.Settings) { s.Metronome.Beats = 0 },
		"volume":  func(s *store.Settings) { s.Metronome.Volume = 101 },
		"toomany": func(s *store.Settings) {
			s.Reminders.Times = []string{"01:00", "02:00", "03:00", "04:00", "05:00", "06:00", "07:00", "08:00", "09:00"}
		},
	}
	for name, f := range mut {
		s := good
		s.Reminders.Times = append([]string{}, good.Reminders.Times...)
		s.Reminders.Days = append([]int{}, good.Reminders.Days...)
		f(&s)
		if r := c.do("PUT", "/api/settings", s); r.Code != 400 {
			t.Errorf("%s accepted (%d)", name, r.Code)
		}
	}
	st := decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if st.Settings.Timezone != "America/Sao_Paulo" {
		t.Fatal("rejected updates must not change settings")
	}
}

func TestSongsAreEnteredByTheUser(t *testing.T) {
	c := newClient(t)
	c.login()
	st := decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if len(st.Songs) != 0 {
		t.Fatalf("a fresh install must start with no songs: %+v", st.Songs)
	}
	song := map[string]any{"title": "  Minha Música ", "artist": "Banda X", "seconds": 185, "bpm": 160, "stage": 2, "notes": "ponte"}
	r := c.do("PUT", "/api/songs/my-song-1", song)
	if r.Code != 200 {
		t.Fatalf("create: %d %s", r.Code, r.Body)
	}
	created := decodeBody[store.Song](t, r)
	if created.Title != "Minha Música" || created.CreatedAt.IsZero() {
		t.Fatalf("created: %+v", created)
	}
	// an update keeps the creation time, so the list order is stable
	c.srv.cfg.Now = func() time.Time { return time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC) }
	song["stage"] = 3
	updated := decodeBody[store.Song](t, c.do("PUT", "/api/songs/my-song-1", song))
	if updated.Stage != 3 || !updated.CreatedAt.Equal(created.CreatedAt) || !updated.UpdatedAt.After(created.CreatedAt) {
		t.Fatalf("updated: %+v", updated)
	}
	bad := []map[string]any{
		{"title": ""},
		{"title": "   "},
		{"title": strings.Repeat("a", 121)},
		{"title": "x", "stage": 6},
		{"title": "x", "bpm": 5},
		{"title": "x", "seconds": -1},
		{"title": "x", "seconds": 99999},
		{"title": "x", "notes": strings.Repeat("a", maxNotes+1)},
		{"title": "x", "surprise": 1},
	}
	for i, b := range bad {
		if r := c.do("PUT", "/api/songs/ok-id", b); r.Code != 400 {
			t.Errorf("case %d accepted (%d): %v", i, r.Code, b)
		}
	}
	if r := c.do("PUT", "/api/songs/..%2Fetc", song); r.Code == 200 {
		t.Error("bad id accepted")
	}
	c.do("DELETE", "/api/songs/my-song-1", nil)
	c.do("DELETE", "/api/songs/my-song-1", nil) // idempotent
	st = decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if len(st.Songs) != 0 {
		t.Fatal("song not deleted")
	}
}

func TestWeeksAndBPM(t *testing.T) {
	c := newClient(t)
	c.login()
	if r := c.do("PUT", "/api/weeks/3", map[string]any{"done": true, "notes": "ok"}); r.Code != 200 {
		t.Fatal("week")
	}
	if r := c.do("PUT", "/api/weeks/0", map[string]any{"done": true}); r.Code != 400 {
		t.Fatal("week 0 accepted")
	}
	if r := c.do("PUT", "/api/bpm/palm-8ths", map[string]any{"bpm": 120}); r.Code != 200 {
		t.Fatal("bpm")
	}
	if r := c.do("PUT", "/api/bpm/palm-8ths", map[string]any{"bpm": 5}); r.Code != 400 {
		t.Fatal("bpm 5 accepted")
	}
	st := decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if !st.Weeks["3"].Done || st.ExerciseBPMs["palm-8ths"].BPM != 120 {
		t.Fatalf("state: %+v", st)
	}
}

func packItemIDs(t *testing.T, c *client) []string {
	t.Helper()
	p := decodeBody[struct {
		Review struct {
			Items []struct{ ID string } `json:"items"`
		} `json:"review"`
	}](t, c.do("GET", "/api/pack", nil))
	var ids []string
	for _, it := range p.Review.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestReviewTotalIsComputedServerSide(t *testing.T) {
	c := newClient(t)
	c.login()
	ids := packItemIDs(t, c)
	scores := map[string]int{}
	for _, id := range ids {
		scores[id] = 4
	}
	// a lying client total must be overwritten by the server's own sum
	r := c.do("POST", "/api/reviews", map[string]any{"id": "r1", "date": "2026-03-08", "week": 1, "kind": "weekly", "scores": scores, "total": 45, "priorities": ids[:2]})
	if r.Code != 200 {
		t.Fatalf("review: %d %s", r.Code, r.Body)
	}
	if got := decodeBody[store.Review](t, r); got.Total != 4*len(ids) {
		t.Fatalf("total %d, want %d", got.Total, 4*len(ids))
	}
}

func TestReviewValidation(t *testing.T) {
	c := newClient(t)
	c.login()
	ids := packItemIDs(t, c)
	base := func() map[string]any {
		return map[string]any{"date": "2026-03-08", "week": 1, "kind": "weekly", "scores": map[string]int{ids[0]: 3}}
	}
	cases := map[string]func(m map[string]any){
		"kind":     func(m map[string]any) { m["kind"] = "monthly" },
		"score":    func(m map[string]any) { m["scores"] = map[string]int{ids[0]: 6} },
		"item":     func(m map[string]any) { m["scores"] = map[string]int{"nope": 3} },
		"prio":     func(m map[string]any) { m["priorities"] = []string{ids[0], ids[1], ids[2]} },
		"prioitem": func(m map[string]any) { m["priorities"] = []string{"nope"} },
		"voice":    func(m map[string]any) { m["voiceScore"] = 12 },
	}
	for name, f := range cases {
		m := base()
		f(m)
		if r := c.do("POST", "/api/reviews", m); r.Code != 400 {
			t.Errorf("%s accepted (%d)", name, r.Code)
		}
	}
	m := base()
	m["id"] = "rv"
	c.do("POST", "/api/reviews", m)
	c.do("DELETE", "/api/reviews/rv", nil)
	st := decodeBody[publicState](t, c.do("GET", "/api/state", nil))
	if len(st.Reviews) != 0 {
		t.Fatal("review not deleted")
	}
}

// ---- backup --------------------------------------------------------------

func TestExportImportRoundTripExcludesSecrets(t *testing.T) {
	a := newClient(t)
	a.login()
	a.do("POST", "/api/logs", map[string]any{"id": "l1", "date": "2026-03-04", "durationSec": 600})
	a.do("PUT", "/api/songs/s02", map[string]any{"title": "Teste", "bpm": 150, "stage": 1})
	exp := a.do("GET", "/api/export", nil)
	if exp.Code != 200 || !strings.Contains(exp.Header().Get("Content-Disposition"), "pulso-backup-2026-03-04") {
		t.Fatalf("export: %d %v", exp.Code, exp.Header())
	}
	for _, secret := range []string{"passwordHash", "tokenHash", "vapid", "p256dh"} {
		if strings.Contains(exp.Body.String(), secret) {
			t.Fatalf("export leaks %q", secret)
		}
	}
	b := newClient(t)
	b.login()
	r := b.do("POST", "/api/import", exp.Body.String())
	if r.Code != 200 {
		t.Fatalf("import: %d %s", r.Code, r.Body)
	}
	st := decodeBody[publicState](t, b.do("GET", "/api/state", nil))
	if len(st.Logs) != 1 || st.Songs["s02"].BPM != 150 {
		t.Fatalf("import lost data: %+v", st)
	}
}

func TestImportRejectsBadData(t *testing.T) {
	c := newClient(t)
	c.login()
	base := store.DefaultSettings()
	mk := func(mut func(m map[string]any)) string {
		raw, _ := json.Marshal(map[string]any{"settings": base, "logs": []any{}, "songs": map[string]any{}, "reviews": []any{}, "weeks": map[string]any{}, "exerciseBpms": map[string]any{}})
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		mut(m)
		out, _ := json.Marshal(m)
		return string(out)
	}
	bad := map[string]func(m map[string]any){
		"dup log": func(m map[string]any) {
			l := map[string]any{"id": "a", "date": "2026-03-04", "durationSec": 1}
			m["logs"] = []any{l, l}
		},
		"bad song":       func(m map[string]any) { m["songs"] = map[string]any{"zzz": map[string]any{"stage": 1}} }, // no title
		"bad song stage": func(m map[string]any) { m["songs"] = map[string]any{"zzz": map[string]any{"title": "x", "stage": 9}} },
		"bad week":       func(m map[string]any) { m["weeks"] = map[string]any{"x": map[string]any{"done": true}} },
		"bad bpm":        func(m map[string]any) { m["exerciseBpms"] = map[string]any{"k": map[string]any{"bpm": 1}} },
	}
	for name, f := range bad {
		if r := c.do("POST", "/api/import", mk(f)); r.Code != 400 {
			t.Errorf("%s accepted (%d)", name, r.Code)
		}
	}
	if r := c.do("POST", "/api/import", mk(func(m map[string]any) {})); r.Code != 200 {
		t.Fatalf("valid empty import: %d", r.Code)
	}
}

// ---- push ----------------------------------------------------------------

func TestPushSubscribeFlow(t *testing.T) {
	c := newClient(t)
	c.login()
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)
	b64 := base64.RawURLEncoding
	sub := map[string]any{"endpoint": "https://push.example.com/abc", "keys": map[string]string{"p256dh": b64.EncodeToString(ua.PublicKey().Bytes()), "auth": b64.EncodeToString(authSecret)}}
	if r := c.do("POST", "/api/push/subscribe", sub); r.Code != 201 {
		t.Fatalf("subscribe: %d %s", r.Code, r.Body)
	}
	c.do("POST", "/api/push/subscribe", sub) // same endpoint: replaced, not duplicated
	n := 0
	c.srv.cfg.Store.View(func(d *store.Data) { n = len(d.Push) })
	if n != 1 {
		t.Fatalf("%d subscriptions stored", n)
	}
	bad := map[string]any{"endpoint": "http://insecure.example.com/x", "keys": sub["keys"]}
	if r := c.do("POST", "/api/push/subscribe", bad); r.Code != 400 {
		t.Fatal("http endpoint accepted")
	}
	bad = map[string]any{"endpoint": "https://push.example.com/abc", "keys": map[string]string{"p256dh": "AAAA", "auth": "AAAA"}}
	if r := c.do("POST", "/api/push/subscribe", bad); r.Code != 400 {
		t.Fatal("bad keys accepted")
	}
	if r := c.do("POST", "/api/push/test", nil); r.Code != 200 {
		t.Fatalf("test push: %d", r.Code)
	}
	c.srv.cfg.Notifier = &fakePusher{err: errors.New("down")}
	if r := c.do("POST", "/api/push/test", nil); r.Code != 502 {
		t.Fatalf("failed test push: %d", r.Code)
	}
	c.do("POST", "/api/push/unsubscribe", map[string]string{"endpoint": "https://push.example.com/abc"})
	c.srv.cfg.Store.View(func(d *store.Data) { n = len(d.Push) })
	if n != 0 {
		t.Fatal("not unsubscribed")
	}
}

func TestUnknownAPIPathIs404JSON(t *testing.T) {
	c := newClient(t)
	r := c.do("GET", "/api/nothing", nil)
	if r.Code != 404 || !strings.Contains(r.Header().Get("Content-Type"), "json") {
		t.Fatalf("%d %s", r.Code, r.Header().Get("Content-Type"))
	}
}
