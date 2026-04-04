package timer

import "time"

// SessionType identifies the kind of Pomodoro session.
type SessionType string

const (
	// Work represents a focus session.
	Work SessionType = "work"
	// ShortBreak represents a short recovery break.
	ShortBreak SessionType = "short_break"
	// LongBreak represents a long recovery break.
	LongBreak SessionType = "long_break"
)

// IsWork reports whether the session type is a work session.
func (s SessionType) IsWork() bool {
	return s == Work
}

// Label returns a human-readable label for the session type.
func (s SessionType) Label() string {
	switch s {
	case Work:
		return "Work"
	case ShortBreak:
		return "Short Break"
	case LongBreak:
		return "Long Break"
	default:
		return "Unknown"
	}
}

// Session stores the details of a Pomodoro work or break session.
type Session struct {
	ID          uint64        `json:"id"`
	Type        SessionType   `json:"type"`
	Duration    time.Duration `json:"duration"`
	StartedAt   time.Time     `json:"started_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	Completed   bool          `json:"completed"`
	Notes       string        `json:"notes,omitempty"`
}
