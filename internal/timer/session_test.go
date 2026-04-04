package timer

import (
	"testing"
	"time"
)

func TestSessionTypeIsWork(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		sessionType SessionType
		want        bool
	}{
		{name: "work", sessionType: Work, want: true},
		{name: "short break", sessionType: ShortBreak, want: false},
		{name: "long break", sessionType: LongBreak, want: false},
		{name: "unknown", sessionType: SessionType("custom"), want: false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.sessionType.IsWork(); got != tt.want {
				t.Fatalf("IsWork() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSessionTypeLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		sessionType SessionType
		want        string
	}{
		{name: "work", sessionType: Work, want: "Work"},
		{name: "short break", sessionType: ShortBreak, want: "Short Break"},
		{name: "long break", sessionType: LongBreak, want: "Long Break"},
		{name: "unknown", sessionType: SessionType("custom"), want: "Unknown"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.sessionType.Label(); got != tt.want {
				t.Fatalf("Label() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSessionFields(t *testing.T) {
	t.Parallel()

	startedAt := time.Now().UTC().Truncate(time.Second)
	completedAt := startedAt.Add(25 * time.Minute)

	session := Session{
		ID:          42,
		Type:        Work,
		Duration:    25 * time.Minute,
		StartedAt:   startedAt,
		CompletedAt: &completedAt,
		Completed:   true,
		Notes:       "deep work",
	}

	if session.ID != 42 {
		t.Fatalf("ID = %d, want 42", session.ID)
	}

	if session.Type != Work {
		t.Fatalf("Type = %q, want %q", session.Type, Work)
	}

	if !session.Type.IsWork() {
		t.Fatal("Type.IsWork() = false, want true")
	}

	if session.Duration != 25*time.Minute {
		t.Fatalf("Duration = %s, want %s", session.Duration, 25*time.Minute)
	}

	if session.StartedAt != startedAt {
		t.Fatalf("StartedAt = %v, want %v", session.StartedAt, startedAt)
	}

	if session.CompletedAt == nil || !session.CompletedAt.Equal(completedAt) {
		t.Fatalf("CompletedAt = %v, want %v", session.CompletedAt, completedAt)
	}

	if !session.Completed {
		t.Fatal("Completed = false, want true")
	}

	if session.Notes != "deep work" {
		t.Fatalf("Notes = %q, want %q", session.Notes, "deep work")
	}
}
