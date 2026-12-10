package api

import (
	"net/http"
	"strings"
	"time"

	"pulso/internal/auth"
	"pulso/internal/store"
)

func (s *Server) sessionValid(r *http.Request) bool {
	c, err := r.Cookie(auth.CookieName)
	if err != nil || c.Value == "" {
		return false
	}
	h := auth.HashToken(c.Value)
	now := s.cfg.Now()
	ok := false
	s.cfg.Store.View(func(d *store.Data) {
		for _, sess := range d.Sessions {
			if sess.TokenHash == h && now.Before(sess.ExpiresAt) {
				ok = true
				return
			}
		}
	})
	return ok
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.sessionValid(r) {
			writeErr(w, 401, "unauthorized", "login required")
			return
		}
		next(w, r)
	}
}

func (s *Server) setCookie(w http.ResponseWriter, r *http.Request, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, Secure: s.secure(r), SameSite: http.SameSiteLaxMode,
	})
}

// startSession stores a new session and sets the cookie.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request) error {
	token, hash, err := auth.NewToken()
	if err != nil {
		return err
	}
	now := s.cfg.Now()
	exp := now.Add(auth.SessionTTL)
	ua := r.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	if err := s.cfg.Store.Update(func(d *store.Data) error {
		kept := d.Sessions[:0]
		for _, x := range d.Sessions { // drop expired
			if now.Before(x.ExpiresAt) {
				kept = append(kept, x)
			}
		}
		d.Sessions = append(kept, store.Session{TokenHash: hash, CreatedAt: now, ExpiresAt: exp, UserAgent: ua})
		if len(d.Sessions) > 20 { // keep the newest 20
			d.Sessions = d.Sessions[len(d.Sessions)-20:]
		}
		return nil
	}); err != nil {
		return err
	}
	s.setCookie(w, r, token, exp)
	return nil
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	var hasUser bool
	var name string
	s.cfg.Store.View(func(d *store.Data) {
		hasUser = d.User != nil
		if d.User != nil {
			name = d.User.Name
		}
	})
	authed := s.sessionValid(r)
	out := map[string]any{"setup": hasUser, "authenticated": authed, "pack": map[string]any{"id": s.cfg.Pack.ID, "version": s.cfg.Pack.Version}}
	if authed {
		out["name"] = name
	}
	writeJSON(w, 200, out)
}

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in, 4<<10) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Name) > 60 {
		writeErr(w, 400, "bad_name", "name too long")
		return
	}
	hash, err := s.cfg.Hash(in.Password)
	if err != nil {
		writeErr(w, 400, "weak_password", err.Error())
		return
	}
	created := false
	err = s.cfg.Store.Update(func(d *store.Data) error {
		if d.User != nil {
			return nil
		}
		d.User = &store.User{Name: in.Name, PasswordHash: hash, CreatedAt: s.cfg.Now()}
		created = true
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	if !created {
		writeErr(w, 409, "already_setup", "the account already exists")
		return
	}
	if err := s.startSession(w, r); err != nil {
		writeErr(w, 500, "session", "could not start session")
		return
	}
	writeJSON(w, 201, map[string]bool{"ok": true})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if !s.ipLimit.Allowed(ip) || !s.allLimit.Allowed("all") {
		w.Header().Set("Retry-After", "900")
		writeErr(w, 429, "rate_limited", auth.ErrTooMany.Error())
		return
	}
	var in credentials
	if !decode(w, r, &in, 4<<10) {
		return
	}
	var hash string
	s.cfg.Store.View(func(d *store.Data) {
		if d.User != nil {
			hash = d.User.PasswordHash
		}
	})
	if hash == "" {
		writeErr(w, 409, "not_setup", "run first-time setup")
		return
	}
	if !auth.VerifyPassword(in.Password, hash) {
		s.ipLimit.Fail(ip)
		s.allLimit.Fail("all")
		writeErr(w, 401, "bad_credentials", "wrong password")
		return
	}
	s.ipLimit.Reset(ip)
	if err := s.startSession(w, r); err != nil {
		writeErr(w, 500, "session", "could not start session")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.CookieName); err == nil {
		h := auth.HashToken(c.Value)
		_ = s.cfg.Store.Update(func(d *store.Data) error {
			kept := d.Sessions[:0]
			for _, x := range d.Sessions {
				if x.TokenHash != h {
					kept = append(kept, x)
				}
			}
			d.Sessions = kept
			return nil
		})
	}
	s.setCookie(w, r, "", time.Unix(0, 0))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !decode(w, r, &in, 4<<10) {
		return
	}
	ip := s.clientIP(r)
	if !s.ipLimit.Allowed(ip) {
		writeErr(w, 429, "rate_limited", auth.ErrTooMany.Error())
		return
	}
	var cur string
	s.cfg.Store.View(func(d *store.Data) { cur = d.User.PasswordHash })
	if !auth.VerifyPassword(in.Current, cur) {
		s.ipLimit.Fail(ip)
		writeErr(w, 401, "bad_credentials", "wrong current password")
		return
	}
	hash, err := s.cfg.Hash(in.New)
	if err != nil {
		writeErr(w, 400, "weak_password", err.Error())
		return
	}
	keep := ""
	if c, err := r.Cookie(auth.CookieName); err == nil {
		keep = auth.HashToken(c.Value)
	}
	if err := s.cfg.Store.Update(func(d *store.Data) error {
		d.User.PasswordHash = hash
		kept := d.Sessions[:0] // sign out every other device
		for _, x := range d.Sessions {
			if x.TokenHash == keep {
				kept = append(kept, x)
			}
		}
		d.Sessions = kept
		return nil
	}); err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
