// Package notify delivers a reminder through every configured channel:
// Web Push subscriptions and an optional generic webhook (ntfy-compatible).
package notify

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pulso/internal/push"
	"pulso/internal/store"
)

// ErrNoChannel means there was nowhere to send the message.
var ErrNoChannel = errors.New("no notification channel configured")

// Notifier fans a message out to push subscriptions and the webhook.
type Notifier struct {
	Store  *store.Store
	Sender *push.Sender
	HTTP   *http.Client
}

// New builds a Notifier with a short-timeout HTTP client for webhooks.
func New(st *store.Store, sender *push.Sender) *Notifier {
	return &Notifier{Store: st, Sender: sender, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// EnsureVAPID loads the VAPID keys from the store, generating them on first run.
func EnsureVAPID(st *store.Store) (push.Keys, error) {
	var keys push.Keys
	st.View(func(d *store.Data) {
		if d.VAPID != nil {
			keys = push.Keys{Private: d.VAPID.Private, Public: d.VAPID.Public}
		}
	})
	if keys.Public != "" {
		return keys, nil
	}
	err := st.Update(func(d *store.Data) error {
		if d.VAPID != nil { // lost a race
			keys = push.Keys{Private: d.VAPID.Private, Public: d.VAPID.Public}
			return nil
		}
		k, err := push.GenerateKeys()
		if err != nil {
			return err
		}
		keys = k
		d.VAPID = &store.VAPID{Private: k.Private, Public: k.Public}
		return nil
	})
	return keys, err
}

// Notify sends msg everywhere. It returns the number of successful deliveries.
// Dead push subscriptions (404/410) are removed. If nothing is configured it
// returns ErrNoChannel; if channels exist but all failed, the first error.
func (n *Notifier) Notify(ctx context.Context, msg push.Message) (int, error) {
	var subs []store.PushSubscription
	var hook string
	n.Store.View(func(d *store.Data) {
		subs = append(subs, d.Push...)
		hook = d.Settings.Reminders.WebhookURL
	})
	if len(subs) == 0 && hook == "" {
		return 0, ErrNoChannel
	}
	delivered := 0
	var firstErr error
	var gone []string
	for _, s := range subs {
		err := n.Sender.Send(ctx, push.Subscription{Endpoint: s.Endpoint, P256dh: s.P256dh, Auth: s.Auth}, msg.Marshal())
		switch {
		case err == nil:
			delivered++
		case errors.Is(err, push.ErrGone):
			gone = append(gone, s.Endpoint)
		default:
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if len(gone) > 0 {
		_ = n.Store.Update(func(d *store.Data) error {
			kept := d.Push[:0]
			for _, s := range d.Push {
				dead := false
				for _, g := range gone {
					if s.Endpoint == g {
						dead = true
					}
				}
				if !dead {
					kept = append(kept, s)
				}
			}
			d.Push = kept
			return nil
		})
	}
	if hook != "" {
		if err := n.webhook(ctx, hook, msg); err != nil {
			if firstErr == nil {
				firstErr = err
			}
		} else {
			delivered++
		}
	}
	if delivered == 0 {
		if firstErr == nil {
			firstErr = ErrNoChannel
		}
		return 0, firstErr
	}
	return delivered, nil
}

// webhook posts the body as plain text with ntfy-style headers, which other
// services can read too.
func (n *Notifier) webhook(ctx context.Context, url string, msg push.Message) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(msg.Body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("Title", asciiHeader(msg.Title))
	req.Header.Set("Tags", "guitar")
	resp, err := n.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("webhook answered %d", resp.StatusCode)
	}
	return nil
}

func asciiHeader(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r < 0x7f {
			b.WriteRune(r)
		}
	}
	return b.String()
}
