package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"time"

	"pulso/internal/push"
	"pulso/internal/scheduler"
	"pulso/internal/store"
)

func randSuffix() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) handlePushKey(w http.ResponseWriter, r *http.Request) {
	var pub string
	s.cfg.Store.View(func(d *store.Data) {
		if d.VAPID != nil {
			pub = d.VAPID.Public
		}
	})
	writeJSON(w, 200, map[string]string{"publicKey": pub})
}

type subscribeBody struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	ExpirationTime *float64 `json:"expirationTime"`
}

func (s *Server) handlePushSubscribe(w http.ResponseWriter, r *http.Request) {
	var in subscribeBody
	if !decode(w, r, &in, 8<<10) {
		return
	}
	u, err := url.Parse(in.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(in.Endpoint) > 1000 {
		writeErr(w, 400, "invalid", "endpoint must be an https URL")
		return
	}
	// make sure we can actually encrypt to this subscription
	if _, err := push.Encrypt([]byte("x"), in.Keys.P256dh, in.Keys.Auth); err != nil {
		writeErr(w, 400, "invalid", "bad subscription keys")
		return
	}
	sub := store.PushSubscription{Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth, CreatedAt: s.cfg.Now()}
	err = s.cfg.Store.Update(func(d *store.Data) error {
		for i := range d.Push {
			if d.Push[i].Endpoint == sub.Endpoint {
				d.Push[i] = sub
				return nil
			}
		}
		if len(d.Push) >= 20 {
			d.Push = d.Push[1:]
		}
		d.Push = append(d.Push, sub)
		return nil
	})
	if err != nil {
		writeErr(w, 500, "store", "could not save")
		return
	}
	writeJSON(w, 201, map[string]bool{"ok": true})
}

func (s *Server) handlePushUnsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if !decode(w, r, &in, 4<<10) {
		return
	}
	_ = s.cfg.Store.Update(func(d *store.Data) error {
		kept := d.Push[:0]
		for _, p := range d.Push {
			if p.Endpoint != in.Endpoint {
				kept = append(kept, p)
			}
		}
		d.Push = kept
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Notifier == nil {
		writeErr(w, 503, "unavailable", "notifications are disabled")
		return
	}
	var lang string
	s.cfg.Store.View(func(d *store.Data) { lang = d.Settings.Language })
	msg := scheduler.Message(lang)
	if lang == "en" {
		msg.Body = "Test notification. Reminders are working."
	} else {
		msg.Body = "Notificação de teste. Os lembretes estão funcionando."
	}
	msg.Tag = "test"
	ctx, cancel := contextWithTimeout(r, 20*time.Second)
	defer cancel()
	n, err := s.cfg.Notifier.Notify(ctx, msg)
	if err != nil {
		writeErr(w, 502, "delivery_failed", err.Error())
		return
	}
	writeJSON(w, 200, map[string]int{"delivered": n})
}
