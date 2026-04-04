package timer

import (
	"testing"
	"time"
)

func TestTimerStart(t *testing.T) {
	t.Parallel()

	timer := NewTimer(Session{
		Type:     Work,
		Duration: 25 * time.Minute,
	})

	timer.Start()

	if timer.State != Running {
		t.Fatalf("State = %q, want %q", timer.State, Running)
	}

	if timer.Remaining != 25*time.Minute {
		t.Fatalf("Remaining = %s, want %s", timer.Remaining, 25*time.Minute)
	}

	if timer.Current.StartedAt.IsZero() {
		t.Fatal("StartedAt is zero, want non-zero value")
	}
}

func TestTimerPauseAndResume(t *testing.T) {
	t.Parallel()

	timer := NewTimer(Session{
		Type:     Work,
		Duration: 5 * time.Minute,
	})

	timer.Start()
	timer.Tick()
	timer.Pause()

	if timer.State != Paused {
		t.Fatalf("State after Pause() = %q, want %q", timer.State, Paused)
	}

	remaining := timer.Remaining
	elapsed := timer.Elapsed

	timer.Tick()

	if timer.Remaining != remaining {
		t.Fatalf("Remaining after paused Tick() = %s, want %s", timer.Remaining, remaining)
	}

	if timer.Elapsed != elapsed {
		t.Fatalf("Elapsed after paused Tick() = %s, want %s", timer.Elapsed, elapsed)
	}

	timer.Resume()

	if timer.State != Running {
		t.Fatalf("State after Resume() = %q, want %q", timer.State, Running)
	}
}

func TestTimerReset(t *testing.T) {
	t.Parallel()

	timer := NewTimer(Session{
		Type:     ShortBreak,
		Duration: 5 * time.Minute,
	})

	timer.Start()
	timer.Tick()
	timer.Reset()

	if timer.State != Idle {
		t.Fatalf("State after Reset() = %q, want %q", timer.State, Idle)
	}

	if timer.Remaining != 5*time.Minute {
		t.Fatalf("Remaining after Reset() = %s, want %s", timer.Remaining, 5*time.Minute)
	}

	if timer.Elapsed != 0 {
		t.Fatalf("Elapsed after Reset() = %s, want 0", timer.Elapsed)
	}

	if timer.Current.Completed {
		t.Fatal("Current.Completed = true, want false")
	}

	if timer.Current.CompletedAt != nil {
		t.Fatalf("Current.CompletedAt = %v, want nil", timer.Current.CompletedAt)
	}
}

func TestTimerTickCountdownToZero(t *testing.T) {
	t.Parallel()

	timer := NewTimer(Session{
		Type:     Work,
		Duration: 3 * time.Second,
	})

	timer.Start()

	for i := 0; i < 3; i++ {
		timer.Tick()
	}

	if timer.State != Finished {
		t.Fatalf("State = %q, want %q", timer.State, Finished)
	}

	if timer.Remaining != 0 {
		t.Fatalf("Remaining = %s, want 0", timer.Remaining)
	}

	if timer.Elapsed != 3*time.Second {
		t.Fatalf("Elapsed = %s, want %s", timer.Elapsed, 3*time.Second)
	}

	if !timer.Done() {
		t.Fatal("Done() = false, want true")
	}

	if !timer.Current.Completed {
		t.Fatal("Current.Completed = false, want true")
	}

	if timer.Current.CompletedAt == nil {
		t.Fatal("Current.CompletedAt = nil, want non-nil")
	}
}
