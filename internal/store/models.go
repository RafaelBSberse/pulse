// Package store keeps all of Pulso's state in a single JSON file.
//
// Pulso is a single-user app, so a small file written atomically is enough and
// keeps the server free of third-party dependencies. The Store interface
// surface (View/Update) is deliberately tiny so a SQLite backend can replace it.
package store

import "time"

// Data is the whole persisted state.
type Data struct {
	Version  int       `json:"version"`
	User     *User     `json:"user,omitempty"`
	Sessions []Session `json:"sessions,omitempty"` // login sessions
	VAPID    *VAPID    `json:"vapid,omitempty"`

	Settings     Settings                `json:"settings"`
	Logs         []PracticeLog           `json:"logs"`
	Songs        map[string]Song         `json:"songs"`
	Reviews      []Review                `json:"reviews"`
	Weeks        map[string]WeekProgress `json:"weeks"`
	ExerciseBPMs map[string]BPMRecord    `json:"exerciseBpms"`
	Push         []PushSubscription      `json:"push,omitempty"`
	RemindersLog map[string]time.Time    `json:"remindersLog,omitempty"` // "date|HH:MM" -> sent at
}

// User is the one and only account.
type User struct {
	Name         string    `json:"name"`
	PasswordHash string    `json:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Session is a login session; only the SHA-256 of the token is stored.
type Session struct {
	TokenHash string    `json:"tokenHash"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	UserAgent string    `json:"userAgent,omitempty"`
}

// VAPID holds the Web Push application server key pair.
type VAPID struct {
	Private string `json:"private"` // base64url raw 32-byte scalar
	Public  string `json:"public"`  // base64url uncompressed point
}

// Settings are edited from the app.
type Settings struct {
	Language  string    `json:"language"`  // "pt-BR" or "en"
	Timezone  string    `json:"timezone"`  // IANA name
	PlanStart string    `json:"planStart"` // YYYY-MM-DD, the Monday of week 1
	Reminders Reminders `json:"reminders"`
	Metronome Metronome `json:"metronome"`
}

// Reminders configure the "you have not practiced today" nudge.
type Reminders struct {
	Enabled    bool     `json:"enabled"`
	Times      []string `json:"times"`      // "HH:MM" in Timezone
	Days       []int    `json:"days"`       // 1=Monday ... 7=Sunday
	WebhookURL string   `json:"webhookUrl"` // optional, e.g. an ntfy.sh topic URL
}

// Metronome holds the user's metronome preferences.
type Metronome struct {
	Beats     int    `json:"beats"`     // beats per bar
	ClickMode string `json:"clickMode"` // "all", "one", "twoFour"
	Volume    int    `json:"volume"`    // 0-100
}

// PracticeLog is one finished (or partial) practice session.
type PracticeLog struct {
	ID          string         `json:"id"`
	Date        string         `json:"date"` // YYYY-MM-DD in the user's timezone
	StartedAt   time.Time      `json:"startedAt"`
	DurationSec int            `json:"durationSec"`
	Week        int            `json:"week"`
	Day         int            `json:"day"` // 1=Monday
	BlocksDone  []string       `json:"blocksDone"`
	VoiceScore  *int           `json:"voiceScore,omitempty"` // 0-10
	Notes       string         `json:"notes,omitempty"`
	BPMs        map[string]int `json:"bpms,omitempty"` // exercise key -> BPM reached
}

// Song is one entry of the user's own repertoire (entered by hand in the app).
type Song struct {
	Title     string    `json:"title"`
	Artist    string    `json:"artist,omitempty"`
	Seconds   int       `json:"seconds,omitempty"` // duration, 0 = unknown
	BPM       int       `json:"bpm"`               // measured BPM, 0 = unknown
	Stage     int       `json:"stage"`             // 0..5, see the pack's song method
	Notes     string    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Review is the weekly review ritual (or a show simulation).
type Review struct {
	ID         string         `json:"id"`
	Date       string         `json:"date"`
	Week       int            `json:"week"`
	Kind       string         `json:"kind"`   // "weekly", "sim1", "sim2"
	Scores     map[string]int `json:"scores"` // review item id -> 1..5
	Total      int            `json:"total"`
	VoiceScore *int           `json:"voiceScore,omitempty"`
	Priorities []string       `json:"priorities,omitempty"` // at most 2
	Notes      string         `json:"notes,omitempty"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// WeekProgress records whether a week's milestone was met.
type WeekProgress struct {
	Done      bool      `json:"done"`
	Notes     string    `json:"notes,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// BPMRecord is the best clean BPM reached on an exercise.
type BPMRecord struct {
	BPM       int       `json:"bpm"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// PushSubscription is a browser Web Push subscription.
type PushSubscription struct {
	Endpoint  string    `json:"endpoint"`
	P256dh    string    `json:"p256dh"`
	Auth      string    `json:"auth"`
	CreatedAt time.Time `json:"createdAt"`
}

// DefaultSettings returns the settings used on first run.
func DefaultSettings() Settings {
	return Settings{
		Language:  "pt-BR",
		Timezone:  "UTC",
		PlanStart: "",
		Reminders: Reminders{Enabled: true, Times: []string{"20:00"}, Days: []int{1, 2, 3, 4, 5, 6}},
		Metronome: Metronome{Beats: 4, ClickMode: "all", Volume: 80},
	}
}

func newData() *Data {
	return &Data{
		Version:      1,
		Settings:     DefaultSettings(),
		Logs:         []PracticeLog{},
		Songs:        map[string]Song{},
		Reviews:      []Review{},
		Weeks:        map[string]WeekProgress{},
		ExerciseBPMs: map[string]BPMRecord{},
		RemindersLog: map[string]time.Time{},
	}
}
