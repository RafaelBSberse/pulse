package api

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"pulso/internal/store"
)

const (
	maxNotes   = 4000
	maxLogs    = 50000
	maxReviews = 5000
)

func (s *Server) handlePack(w http.ResponseWriter, r *http.Request) {
	p := s.cfg.Pack
	w.Header().Set("ETag", p.ETag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if r.Header.Get("If-None-Match") == p.ETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(p.Raw)
}

// publicState is everything the app syncs, minus secrets.
type publicState struct {
	Settings     store.Settings                `json:"settings"`
	Logs         []store.PracticeLog           `json:"logs"`
	Songs        map[string]store.Song         `json:"songs"`
	Reviews      []store.Review                `json:"reviews"`
	Weeks        map[string]store.WeekProgress `json:"weeks"`
	ExerciseBPMs map[string]store.BPMRecord    `json:"exerciseBpms"`
}

func snapshot(d *store.Data) publicState {
	return publicState{d.Settings, append([]store.PracticeLog{}, d.Logs...), d.Songs, append([]store.Review{}, d.Reviews...), d.Weeks, d.ExerciseBPMs}
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	var out publicState
	s.cfg.Store.View(func(d *store.Data) { out = snapshot(d) })
	// JSON encoding happens outside the lock; maps are replaced (never mutated)
	// by Update thanks to copy-on-write, so this is safe.
	writeJSON(w, 200, out)
}

// ---- settings ------------------------------------------------------------

func validSettings(st *store.Settings) error {
	if st.Language != "pt-BR" && st.Language != "en" {
		return fmt.Errorf("language must be pt-BR or en")
	}
	if st.Timezone == "" {
		st.Timezone = "UTC"
	}
	if _, err := time.LoadLocation(st.Timezone); err != nil || len(st.Timezone) > 64 {
		return fmt.Errorf("unknown timezone")
	}
	if st.PlanStart != "" && !validDate(st.PlanStart) {
		return fmt.Errorf("planStart must be YYYY-MM-DD")
	}
	r := &st.Reminders
	if len(r.Times) > 8 {
		return fmt.Errorf("at most 8 reminder times")
	}
	seen := map[string]bool{}
	for _, t := range r.Times {
		if !timeRe.MatchString(t) || seen[t] {
			return fmt.Errorf("reminder times must be unique HH:MM")
		}
		seen[t] = true
	}
	sort.Strings(r.Times)
	days := map[int]bool{}
	for _, d := range r.Days {
		if d < 1 || d > 7 || days[d] {
			return fmt.Errorf("reminder days must be unique numbers 1-7")
		}
		days[d] = true
	}
	sort.Ints(r.Days)
	if r.Times == nil {
		r.Times = []string{}
	}
	if r.Days == nil {
		r.Days = []int{}
	}
	if r.WebhookURL != "" {
		u, err := url.Parse(r.WebhookURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(r.WebhookURL) > 500 {
			return fmt.Errorf("webhookUrl must be an http(s) URL")
		}
	}
	m := &st.Metronome
	if m.Beats < 1 || m.Beats > 16 {
		return fmt.Errorf("beats must be 1-16")
	}
	switch m.ClickMode {
	case "all", "one", "twoFour":
	default:
		return fmt.Errorf("clickMode must be all, one or twoFour")
	}
	if m.Volume < 0 || m.Volume > 100 {
		return fmt.Errorf("volume must be 0-100")
	}
	return nil
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	var in store.Settings
	if !decode(w, r, &in, 16<<10) {
		return
	}
	if err := validSettings(&in); err != nil {
		writeErr(w, 400, "invalid", err.Error())
		return
	}
	if err := s.cfg.Store.Update(func(d *store.Data) error { d.Settings = in; return nil }); err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	writeJSON(w, 200, in)
}

// ---- practice logs -------------------------------------------------------

func (s *Server) validLog(l *store.PracticeLog) error {
	if l.ID == "" {
		l.ID = newID()
	}
	if !idRe.MatchString(l.ID) {
		return fmt.Errorf("bad id")
	}
	if !validDate(l.Date) {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	if l.DurationSec < 0 || l.DurationSec > 24*3600 {
		return fmt.Errorf("durationSec out of range")
	}
	if l.Week < 0 || l.Week > 520 || l.Day < 0 || l.Day > 7 {
		return fmt.Errorf("week/day out of range")
	}
	if len(l.BlocksDone) > 30 {
		return fmt.Errorf("too many blocks")
	}
	for _, b := range l.BlocksDone {
		if !idRe.MatchString(b) {
			return fmt.Errorf("bad block id")
		}
	}
	if l.BlocksDone == nil {
		l.BlocksDone = []string{}
	}
	if l.VoiceScore != nil && (*l.VoiceScore < 0 || *l.VoiceScore > 10) {
		return fmt.Errorf("voiceScore must be 0-10")
	}
	if err := validNotes(l.Notes); err != nil {
		return err
	}
	if len(l.BPMs) > 40 {
		return fmt.Errorf("too many bpms")
	}
	for k, v := range l.BPMs {
		if !idRe.MatchString(k) || v < 20 || v > 400 {
			return fmt.Errorf("bad bpm entry %q", k)
		}
	}
	if l.StartedAt.IsZero() {
		l.StartedAt = s.cfg.Now()
	}
	return nil
}

func validNotes(n string) error {
	if utf8.RuneCountInString(n) > maxNotes {
		return fmt.Errorf("notes too long")
	}
	return nil
}

// handlePostLog upserts by id, so the offline queue can safely retry.
func (s *Server) handlePostLog(w http.ResponseWriter, r *http.Request) {
	var in store.PracticeLog
	if !decode(w, r, &in, 32<<10) {
		return
	}
	if err := s.validLog(&in); err != nil {
		writeErr(w, 400, "invalid", err.Error())
		return
	}
	err := s.cfg.Store.Update(func(d *store.Data) error {
		for i := range d.Logs {
			if d.Logs[i].ID == in.ID {
				d.Logs[i] = in
				return nil
			}
		}
		if len(d.Logs) >= maxLogs {
			return fmt.Errorf("log limit reached")
		}
		d.Logs = append(d.Logs, in)
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", err.Error())
		return
	}
	writeJSON(w, 200, in)
}

func (s *Server) handleDeleteLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = s.cfg.Store.Update(func(d *store.Data) error {
		kept := d.Logs[:0]
		for _, l := range d.Logs {
			if l.ID != id {
				kept = append(kept, l)
			}
		}
		d.Logs = kept
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true}) // idempotent
}

// ---- songs ---------------------------------------------------------------

const maxSongs = 500

// songInput is what the app sends: the user's own song entry.
type songInput struct {
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Seconds int    `json:"seconds"`
	BPM     int    `json:"bpm"`
	Stage   int    `json:"stage"`
	Notes   string `json:"notes"`
}

func (in *songInput) validate() error {
	in.Title = strings.TrimSpace(in.Title)
	in.Artist = strings.TrimSpace(in.Artist)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 120 {
		return fmt.Errorf("title is required (up to 120 characters)")
	}
	if utf8.RuneCountInString(in.Artist) > 120 {
		return fmt.Errorf("artist too long")
	}
	if in.Seconds < 0 || in.Seconds > 3*3600 {
		return fmt.Errorf("seconds must be 0-10800")
	}
	if in.BPM != 0 && (in.BPM < 20 || in.BPM > 400) {
		return fmt.Errorf("bpm must be 0 or 20-400")
	}
	if in.Stage < 0 || in.Stage > 5 {
		return fmt.Errorf("stage must be 0-5")
	}
	return validNotes(in.Notes)
}

// handlePutSong creates or updates one song; the client picks the id, so the
// offline queue can create songs and retry safely.
func (s *Server) handlePutSong(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !idRe.MatchString(id) {
		writeErr(w, 400, "invalid", "bad song id")
		return
	}
	var in songInput
	if !decode(w, r, &in, 8<<10) {
		return
	}
	if err := in.validate(); err != nil {
		writeErr(w, 400, "invalid", err.Error())
		return
	}
	var out store.Song
	err := s.cfg.Store.Update(func(d *store.Data) error {
		old, exists := d.Songs[id]
		if !exists && len(d.Songs) >= maxSongs {
			return fmt.Errorf("song limit reached")
		}
		now := s.cfg.Now()
		created := old.CreatedAt
		if !exists {
			created = now
		}
		out = store.Song{Title: in.Title, Artist: in.Artist, Seconds: in.Seconds, BPM: in.BPM, Stage: in.Stage, Notes: in.Notes, CreatedAt: created, UpdatedAt: now}
		d.Songs[id] = out
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) handleDeleteSong(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = s.cfg.Store.Update(func(d *store.Data) error {
		delete(d.Songs, id)
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true}) // idempotent
}

// ---- reviews -------------------------------------------------------------

func (s *Server) validReview(rv *store.Review) error {
	if rv.ID == "" {
		rv.ID = newID()
	}
	if !idRe.MatchString(rv.ID) {
		return fmt.Errorf("bad id")
	}
	if !validDate(rv.Date) {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	switch rv.Kind {
	case "weekly", "sim1", "sim2":
	default:
		return fmt.Errorf("kind must be weekly, sim1 or sim2")
	}
	if rv.Week < 0 || rv.Week > 520 {
		return fmt.Errorf("week out of range")
	}
	total := 0
	for id, v := range rv.Scores {
		if !s.items[id] {
			return fmt.Errorf("unknown review item %q", id)
		}
		if v < s.scoreMin || v > s.scoreMax {
			return fmt.Errorf("score for %q must be %d-%d", id, s.scoreMin, s.scoreMax)
		}
		total += v
	}
	if rv.Scores == nil {
		rv.Scores = map[string]int{}
	}
	rv.Total = total // never trust the client's sum
	if rv.VoiceScore != nil && (*rv.VoiceScore < 0 || *rv.VoiceScore > 10) {
		return fmt.Errorf("voiceScore must be 0-10")
	}
	if len(rv.Priorities) > 2 {
		return fmt.Errorf("at most 2 priorities")
	}
	for _, p := range rv.Priorities {
		if !s.items[p] {
			return fmt.Errorf("unknown priority %q", p)
		}
	}
	if err := validNotes(rv.Notes); err != nil {
		return err
	}
	if rv.CreatedAt.IsZero() {
		rv.CreatedAt = s.cfg.Now()
	}
	return nil
}

func (s *Server) handlePostReview(w http.ResponseWriter, r *http.Request) {
	var in store.Review
	if !decode(w, r, &in, 16<<10) {
		return
	}
	if err := s.validReview(&in); err != nil {
		writeErr(w, 400, "invalid", err.Error())
		return
	}
	err := s.cfg.Store.Update(func(d *store.Data) error {
		for i := range d.Reviews {
			if d.Reviews[i].ID == in.ID {
				d.Reviews[i] = in
				return nil
			}
		}
		if len(d.Reviews) >= maxReviews {
			return fmt.Errorf("review limit reached")
		}
		d.Reviews = append(d.Reviews, in)
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", err.Error())
		return
	}
	writeJSON(w, 200, in)
}

func (s *Server) handleDeleteReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = s.cfg.Store.Update(func(d *store.Data) error {
		kept := d.Reviews[:0]
		for _, v := range d.Reviews {
			if v.ID != id {
				kept = append(kept, v)
			}
		}
		d.Reviews = kept
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- weeks and exercise BPMs --------------------------------------------

func (s *Server) handlePutWeek(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > 520 {
		writeErr(w, 400, "invalid", "week must be 1-520")
		return
	}
	var in struct {
		Done  bool   `json:"done"`
		Notes string `json:"notes"`
	}
	if !decode(w, r, &in, 8<<10) {
		return
	}
	if err := validNotes(in.Notes); err != nil {
		writeErr(w, 400, "invalid", err.Error())
		return
	}
	wp := store.WeekProgress{Done: in.Done, Notes: in.Notes, UpdatedAt: s.cfg.Now()}
	if err := s.cfg.Store.Update(func(d *store.Data) error { d.Weeks[strconv.Itoa(n)] = wp; return nil }); err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	writeJSON(w, 200, wp)
}

func (s *Server) handlePutBPM(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !idRe.MatchString(key) {
		writeErr(w, 400, "invalid", "bad exercise key")
		return
	}
	var in struct {
		BPM int `json:"bpm"`
	}
	if !decode(w, r, &in, 1<<10) {
		return
	}
	if in.BPM < 20 || in.BPM > 400 {
		writeErr(w, 400, "invalid", "bpm must be 20-400")
		return
	}
	rec := store.BPMRecord{BPM: in.BPM, UpdatedAt: s.cfg.Now()}
	err := s.cfg.Store.Update(func(d *store.Data) error {
		if len(d.ExerciseBPMs) >= 500 {
			if _, ok := d.ExerciseBPMs[key]; !ok {
				return fmt.Errorf("too many exercises")
			}
		}
		d.ExerciseBPMs[key] = rec
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", err.Error())
		return
	}
	writeJSON(w, 200, rec)
}

// ---- backup --------------------------------------------------------------

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	var out publicState
	s.cfg.Store.View(func(d *store.Data) { out = snapshot(d) })
	w.Header().Set("Content-Disposition", `attachment; filename="pulso-backup-`+s.cfg.Now().Format("2006-01-02")+`.json"`)
	writeJSON(w, 200, out)
}

func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	var in publicState
	if !decode(w, r, &in, 20<<20) {
		return
	}
	if err := validSettings(&in.Settings); err != nil {
		writeErr(w, 400, "invalid", "settings: "+err.Error())
		return
	}
	if len(in.Logs) > maxLogs || len(in.Reviews) > maxReviews {
		writeErr(w, 400, "invalid", "too many records")
		return
	}
	seen := map[string]bool{}
	for i := range in.Logs {
		if err := s.validLog(&in.Logs[i]); err != nil {
			writeErr(w, 400, "invalid", fmt.Sprintf("log %d: %v", i, err))
			return
		}
		if seen[in.Logs[i].ID] {
			writeErr(w, 400, "invalid", "duplicate log id "+in.Logs[i].ID)
			return
		}
		seen[in.Logs[i].ID] = true
	}
	seen = map[string]bool{}
	for i := range in.Reviews {
		if err := s.validReview(&in.Reviews[i]); err != nil {
			writeErr(w, 400, "invalid", fmt.Sprintf("review %d: %v", i, err))
			return
		}
		if seen[in.Reviews[i].ID] {
			writeErr(w, 400, "invalid", "duplicate review id "+in.Reviews[i].ID)
			return
		}
		seen[in.Reviews[i].ID] = true
	}
	if len(in.Songs) > maxSongs {
		writeErr(w, 400, "invalid", "too many songs")
		return
	}
	for id, sp := range in.Songs {
		si := songInput{Title: sp.Title, Artist: sp.Artist, Seconds: sp.Seconds, BPM: sp.BPM, Stage: sp.Stage, Notes: sp.Notes}
		if !idRe.MatchString(id) || si.validate() != nil {
			writeErr(w, 400, "invalid", "bad song entry "+id)
			return
		}
		sp.Title, sp.Artist = si.Title, si.Artist
		in.Songs[id] = sp
	}
	for k, wp := range in.Weeks {
		if n, err := strconv.Atoi(k); err != nil || n < 1 || n > 520 || validNotes(wp.Notes) != nil {
			writeErr(w, 400, "invalid", "bad week entry "+k)
			return
		}
	}
	for k, b := range in.ExerciseBPMs {
		if !idRe.MatchString(k) || b.BPM < 20 || b.BPM > 400 {
			writeErr(w, 400, "invalid", "bad bpm entry "+k)
			return
		}
	}
	err := s.cfg.Store.Update(func(d *store.Data) error {
		d.Settings = in.Settings
		d.Logs = in.Logs
		d.Reviews = in.Reviews
		d.Songs = nonNilSongs(in.Songs)
		d.Weeks = nonNilWeeks(in.Weeks)
		d.ExerciseBPMs = nonNilBPMs(in.ExerciseBPMs)
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "logs": len(in.Logs), "reviews": len(in.Reviews)})
}

func nonNilSongs(m map[string]store.Song) map[string]store.Song {
	if m == nil {
		return map[string]store.Song{}
	}
	return m
}
func nonNilWeeks(m map[string]store.WeekProgress) map[string]store.WeekProgress {
	if m == nil {
		return map[string]store.WeekProgress{}
	}
	return m
}
func nonNilBPMs(m map[string]store.BPMRecord) map[string]store.BPMRecord {
	if m == nil {
		return map[string]store.BPMRecord{}
	}
	return m
}

func newID() string {
	// short, URL-safe, unique enough for a single-user data set
	return strings.ToLower(strconv.FormatInt(time.Now().UnixNano(), 36)) + randSuffix()
}
