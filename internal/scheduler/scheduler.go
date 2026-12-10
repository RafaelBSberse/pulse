// Package scheduler sends "you have not practiced today" reminders.
package scheduler

import (
	"context"
	"log"
	"time"

	"pulso/internal/push"
	"pulso/internal/store"
)

// Notifier delivers a message; notify.Notifier implements it.
type Notifier interface {
	Notify(ctx context.Context, msg push.Message) (int, error)
}

// Window is how long after a reminder time it may still fire. It lets a
// restarted server catch up, without nagging hours later.
const Window = 45 * time.Minute

// Scheduler checks the clock and fires reminders.
type Scheduler struct {
	Store    *store.Store
	Notifier Notifier
	Interval time.Duration
	Now      func() time.Time
	Logf     func(format string, args ...any)
}

// New returns a scheduler ticking every 30 seconds.
func New(st *store.Store, n Notifier) *Scheduler {
	return &Scheduler{Store: st, Notifier: n, Interval: 30 * time.Second, Now: time.Now, Logf: log.Printf}
}

// Run blocks until ctx is cancelled.
func (s *Scheduler) Run(ctx context.Context) {
	t := time.NewTicker(s.Interval)
	defer t.Stop()
	for {
		s.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Tick fires every reminder that is due and not yet sent. Exposed for tests.
func (s *Scheduler) Tick(ctx context.Context) {
	now := s.Now()
	var st store.Settings
	var practiced bool
	var sent map[string]time.Time
	var loc *time.Location
	s.Store.View(func(d *store.Data) {
		st = d.Settings
		sent = d.RemindersLog
		loc = location(st.Timezone)
		today := now.In(loc).Format("2006-01-02")
		for _, l := range d.Logs {
			if l.Date == today && l.DurationSec > 0 {
				practiced = true
				break
			}
		}
	})
	r := st.Reminders
	if !r.Enabled || practiced {
		return
	}
	local := now.In(loc)
	wd := int(local.Weekday())
	if wd == 0 {
		wd = 7
	}
	if !contains(r.Days, wd) {
		return
	}
	date := local.Format("2006-01-02")
	for _, hhmm := range r.Times {
		slot, ok := slotTime(local, hhmm)
		if !ok || local.Before(slot) || local.After(slot.Add(Window)) {
			continue
		}
		key := date + "|" + hhmm
		if _, done := sent[key]; done {
			continue
		}
		// Mark first: a failing channel must not cause a retry storm every 30 s.
		if err := s.Store.Update(func(d *store.Data) error {
			d.RemindersLog[key] = now
			for k, t := range d.RemindersLog {
				if now.Sub(t) > 14*24*time.Hour {
					delete(d.RemindersLog, k)
				}
			}
			return nil
		}); err != nil {
			s.Logf("reminders: cannot record %s: %v", key, err)
			continue
		}
		n, err := s.Notifier.Notify(ctx, Message(st.Language))
		if err != nil {
			s.Logf("reminders: %s: %v", key, err)
			continue
		}
		s.Logf("reminders: %s delivered to %d channel(s)", key, n)
	}
}

// Message is the localized reminder text.
func Message(lang string) push.Message {
	if lang == "en" {
		return push.Message{Title: "Pulso", Body: "No practice logged today. Even 10 focused minutes count.", URL: "/", Tag: "reminder"}
	}
	return push.Message{Title: "Pulso", Body: "Você ainda não treinou hoje. Até 10 minutos focados contam.", URL: "/", Tag: "reminder"}
}

func location(name string) *time.Location {
	if l, err := time.LoadLocation(name); err == nil {
		return l
	}
	return time.UTC
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func slotTime(day time.Time, hhmm string) (time.Time, bool) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, day.Location()), true
}
