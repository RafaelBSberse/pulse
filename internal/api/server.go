// Package api is Pulso's HTTP layer: auth, JSON endpoints and the SPA.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"pulso/internal/auth"
	"pulso/internal/pack"
	"pulso/internal/push"
	"pulso/internal/store"
)

// Pusher is what the API needs from the notifier (for the "test" button).
type Pusher interface {
	Notify(ctx context.Context, msg push.Message) (int, error)
}

// Config wires the server.
type Config struct {
	Store      *store.Store
	Pack       *pack.Pack
	Notifier   Pusher
	Static     http.Handler // the SPA; may be nil in tests
	TrustProxy bool         // trust X-Forwarded-For / X-Forwarded-Proto
	Now        func() time.Time
	// HashCost lets tests use a cheap hash; production leaves it nil.
	Hash func(password string) (string, error)
}

// Server implements http.Handler.
type Server struct {
	cfg      Config
	mux      *http.ServeMux
	ipLimit  *auth.Limiter
	allLimit *auth.Limiter
	items    map[string]bool
	scoreMin int
	scoreMax int
}

// New builds the server and its routes.
func New(cfg Config) *Server {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Hash == nil {
		cfg.Hash = auth.HashPassword
	}
	s := &Server{
		cfg:      cfg,
		mux:      http.NewServeMux(),
		ipLimit:  auth.NewLimiter(5, 15*time.Minute),
		allLimit: auth.NewLimiter(40, 15*time.Minute),
	}
	s.items, s.scoreMin, s.scoreMax = cfg.Pack.ReviewItemIDs()
	s.routes()
	return s
}

func (s *Server) routes() {
	pub := func(p string, h http.HandlerFunc) { s.mux.HandleFunc(p, h) }
	pri := func(p string, h http.HandlerFunc) { s.mux.HandleFunc(p, s.requireAuth(h)) }

	pub("GET /api/health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]bool{"ok": true}) })
	pub("GET /api/status", s.handleStatus)
	pub("POST /api/setup", s.handleSetup)
	pub("POST /api/login", s.handleLogin)
	pub("POST /api/logout", s.handleLogout)
	pri("POST /api/password", s.handlePassword)

	pri("GET /api/pack", s.handlePack)
	pri("GET /api/state", s.handleState)
	pri("PUT /api/settings", s.handleSettings)
	pri("POST /api/logs", s.handlePostLog)
	pri("DELETE /api/logs/{id}", s.handleDeleteLog)
	pri("PUT /api/songs/{id}", s.handlePutSong)
	pri("DELETE /api/songs/{id}", s.handleDeleteSong)
	pri("POST /api/reviews", s.handlePostReview)
	pri("DELETE /api/reviews/{id}", s.handleDeleteReview)
	pri("PUT /api/weeks/{n}", s.handlePutWeek)
	pri("PUT /api/bpm/{key}", s.handlePutBPM)

	pri("GET /api/push/key", s.handlePushKey)
	pri("POST /api/push/subscribe", s.handlePushSubscribe)
	pri("POST /api/push/unsubscribe", s.handlePushUnsubscribe)
	pri("POST /api/push/test", s.handlePushTest)

	pri("GET /api/export", s.handleExport)
	pri("POST /api/import", s.handleImport)

	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeErr(w, 404, "not_found", "unknown endpoint") })
	if cfg := s.cfg.Static; cfg != nil {
		s.mux.Handle("/", cfg)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
	if s.secure(r) {
		h.Set("Strict-Transport-Security", "max-age=15552000")
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		h.Set("Cache-Control", "no-store")
		// CSRF: browsers cannot add custom headers cross-site without a CORS
		// preflight, which this server never approves.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Pulso") != "1" {
			writeErr(w, 403, "csrf", "missing X-Pulso header")
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

// ---- helpers -------------------------------------------------------------

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, kind, msg string) {
	writeJSON(w, code, apiError{Error: kind, Message: msg})
}

// decode reads a strict JSON body of at most max bytes.
func decode(w http.ResponseWriter, r *http.Request, v any, max int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, 413, "too_large", "request body too large")
		} else {
			writeErr(w, 400, "bad_json", "invalid JSON: "+err.Error())
		}
		return false
	}
	if _, err := dec.Token(); err != io.EOF {
		writeErr(w, 400, "bad_json", "unexpected data after JSON body")
		return false
	}
	return true
}

func (s *Server) secure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return s.cfg.TrustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
			parts := strings.Split(xf, ",")
			return strings.TrimSpace(parts[len(parts)-1]) // the entry added by our proxy
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

var (
	idRe   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timeRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

func validDate(s string) bool {
	if !dateRe.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func contextWithTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}
