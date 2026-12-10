package notify

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pulso/internal/push"
	"pulso/internal/store"
)

func newNotifier(t *testing.T, srv *httptest.Server) (*Notifier, *store.Store) {
	t.Helper()
	st, _ := store.Open(t.TempDir())
	keys, err := EnsureVAPID(st)
	if err != nil {
		t.Fatal(err)
	}
	s := push.NewSender(keys, "mailto:t@example.com")
	n := New(st, s)
	if srv != nil {
		s.Client = srv.Client()
		n.HTTP = srv.Client()
	}
	return n, st
}

func addSub(t *testing.T, st *store.Store, endpoint string) {
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)
	e := func(b []byte) string { return base64RawURL(b) }
	_ = st.Update(func(d *store.Data) error {
		d.Push = append(d.Push, store.PushSubscription{Endpoint: endpoint, P256dh: e(ua.PublicKey().Bytes()), Auth: e(authSecret)})
		return nil
	})
}

func TestEnsureVAPIDIsStable(t *testing.T) {
	st, _ := store.Open(t.TempDir())
	a, _ := EnsureVAPID(st)
	b, _ := EnsureVAPID(st)
	if a.Public == "" || a != b {
		t.Fatal("VAPID keys must be generated once and reused")
	}
}

func TestNoChannel(t *testing.T) {
	n, _ := newNotifier(t, nil)
	if _, err := n.Notify(context.Background(), push.Message{Body: "x"}); !errors.Is(err, ErrNoChannel) {
		t.Fatalf("got %v", err)
	}
}

func TestGoneSubscriptionsArePruned(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dead" {
			w.WriteHeader(http.StatusGone)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	n, st := newNotifier(t, srv)
	addSub(t, st, srv.URL+"/dead")
	addSub(t, st, srv.URL+"/alive")
	got, err := n.Notify(context.Background(), push.Message{Title: "t", Body: "b"})
	if err != nil || got != 1 {
		t.Fatalf("delivered=%d err=%v", got, err)
	}
	st.View(func(d *store.Data) {
		if len(d.Push) != 1 || d.Push[0].Endpoint != srv.URL+"/alive" {
			t.Fatalf("pruning wrong: %+v", d.Push)
		}
	})
}

func TestWebhookReceivesPlainTextWithAsciiTitle(t *testing.T) {
	var body, title string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 200)
		k, _ := r.Body.Read(b)
		body, title = string(b[:k]), r.Header.Get("Title")
	}))
	defer srv.Close()
	n, st := newNotifier(t, srv)
	_ = st.Update(func(d *store.Data) error { d.Settings.Reminders.WebhookURL = srv.URL + "/topic"; return nil })
	got, err := n.Notify(context.Background(), push.Message{Title: "Pulso ♪", Body: "Hora de treinar"})
	if err != nil || got != 1 {
		t.Fatalf("delivered=%d err=%v", got, err)
	}
	if body != "Hora de treinar" || title != "Pulso" {
		t.Fatalf("body=%q title=%q", body, title)
	}
}

func TestAllChannelsFailing(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	n, st := newNotifier(t, srv)
	addSub(t, st, srv.URL+"/x")
	if got, err := n.Notify(context.Background(), push.Message{Body: "b"}); err == nil || got != 0 {
		t.Fatalf("expected failure, got %d %v", got, err)
	}
}
