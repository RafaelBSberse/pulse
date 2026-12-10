package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"pulso/internal/push"
	"pulso/internal/store"
)

type fakeNotifier struct {
	calls []push.Message
	err   error
}

func (f *fakeNotifier) Notify(_ context.Context, m push.Message) (int, error) {
	f.calls = append(f.calls, m)
	if f.err != nil {
		return 0, f.err
	}
	return 1, nil
}

func setup(t *testing.T, mut func(d *store.Data)) (*Scheduler, *fakeNotifier, *time.Time) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Update(func(d *store.Data) error {
		d.Settings.Timezone = "America/Sao_Paulo" // UTC-3, no DST since 2019
		d.Settings.Reminders = store.Reminders{Enabled: true, Times: []string{"20:00"}, Days: []int{1, 2, 3, 4, 5, 6, 7}}
		if mut != nil {
			mut(d)
		}
		return nil
	})
	f := &fakeNotifier{}
	now := time.Date(2026, 3, 4, 23, 0, 0, 0, time.UTC) // Wed 20:00 in Sao Paulo
	s := &Scheduler{Store: st, Notifier: f, Interval: time.Second, Now: func() time.Time { return now }, Logf: func(string, ...any) {}}
	return s, f, &now
}

func TestFiresOnceAtTheConfiguredLocalTime(t *testing.T) {
	s, f, now := setup(t, nil)
	s.Now = func() time.Time { return now.Add(-time.Minute) } // 19:59 local
	s.Tick(context.Background())
	if len(f.calls) != 0 {
		t.Fatal("fired early")
	}
	s.Now = func() time.Time { return *now }
	s.Tick(context.Background())
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatalf("want exactly 1 notification, got %d", len(f.calls))
	}
}

func TestSkipsWhenPracticedToday(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) {
		d.Logs = []store.PracticeLog{{ID: "a", Date: "2026-03-04", DurationSec: 900}}
	})
	s.Tick(context.Background())
	if len(f.calls) != 0 {
		t.Fatal("reminded although practiced today")
	}
}

func TestEmptyLogDoesNotCount(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) {
		d.Logs = []store.PracticeLog{{ID: "a", Date: "2026-03-04", DurationSec: 0}}
	})
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatal("a zero-length log must not silence the reminder")
	}
}

func TestYesterdayDoesNotCount(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) {
		d.Logs = []store.PracticeLog{{ID: "a", Date: "2026-03-03", DurationSec: 900}}
	})
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatal("expected a reminder")
	}
}

func TestRespectsDaysDisabledAndWindow(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) { d.Settings.Reminders.Days = []int{1, 2} }) // Wed=3 not allowed
	s.Tick(context.Background())
	if len(f.calls) != 0 {
		t.Fatal("fired on a disabled weekday")
	}

	s, f, _ = setup(t, func(d *store.Data) { d.Settings.Reminders.Enabled = false })
	s.Tick(context.Background())
	if len(f.calls) != 0 {
		t.Fatal("fired while disabled")
	}

	s, f, now := setup(t, nil)
	s.Now = func() time.Time { return now.Add(Window + time.Minute) }
	s.Tick(context.Background())
	if len(f.calls) != 0 {
		t.Fatal("fired after the window closed")
	}
}

func TestSundayIsDay7AndTimezoneDecidesTheDate(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) { d.Settings.Reminders.Days = []int{7} })
	// Sunday 2026-03-08 20:00 in Sao Paulo = Monday 2026-03-09 in UTC-less terms 23:00 UTC Sunday
	s.Now = func() time.Time { return time.Date(2026, 3, 8, 23, 5, 0, 0, time.UTC) }
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatal("sunday reminder missing")
	}
}

func TestFailedDeliveryIsNotRetriedEveryTick(t *testing.T) {
	s, f, _ := setup(t, nil)
	f.err = errors.New("push service down")
	s.Tick(context.Background())
	s.Tick(context.Background())
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatalf("retry storm: %d attempts", len(f.calls))
	}
}

func TestSeveralTimesAndLanguage(t *testing.T) {
	s, f, now := setup(t, func(d *store.Data) {
		d.Settings.Reminders.Times = []string{"20:00", "21:00"}
		d.Settings.Language = "en"
	})
	s.Tick(context.Background())
	s.Now = func() time.Time { return now.Add(time.Hour) }
	s.Tick(context.Background())
	if len(f.calls) != 2 {
		t.Fatalf("want 2, got %d", len(f.calls))
	}
	if f.calls[0].Body != Message("en").Body {
		t.Fatal("language not applied")
	}
}

func TestBadTimezoneFallsBackToUTC(t *testing.T) {
	s, f, _ := setup(t, func(d *store.Data) {
		d.Settings.Timezone = "Nope/Nowhere"
		d.Settings.Reminders.Times = []string{"23:00"}
	})
	s.Tick(context.Background())
	if len(f.calls) != 1 {
		t.Fatal("UTC fallback failed")
	}
}
