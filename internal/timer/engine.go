package timer

import "time"

// TimerState represents the current lifecycle state of a timer.
type TimerState string

const (
	// Idle indicates the timer is ready to start.
	Idle TimerState = "idle"
	// Running indicates the timer is actively counting down.
	Running TimerState = "running"
	// Paused indicates the timer is temporarily stopped.
	Paused TimerState = "paused"
	// Finished indicates the timer has completed.
	Finished TimerState = "finished"
)

// Timer tracks the state of a single Pomodoro countdown.
type Timer struct {
	State     TimerState
	Remaining time.Duration
	Elapsed   time.Duration
	Current   Session
}

// NewTimer builds a timer for the provided session.
func NewTimer(session Session) *Timer {
	return &Timer{
		State:     Idle,
		Remaining: session.Duration,
		Elapsed:   0,
		Current:   session,
	}
}

// Start begins the timer countdown from the current session duration.
func (t *Timer) Start() {
	if t == nil || t.State == Running {
		return
	}

	if t.State == Finished || t.Remaining <= 0 || t.Remaining > t.Current.Duration {
		t.Reset()
	}

	if t.Current.StartedAt.IsZero() {
		t.Current.StartedAt = time.Now().UTC()
	}

	t.State = Running
}

// Pause freezes an active timer without changing its remaining duration.
func (t *Timer) Pause() {
	if t == nil || t.State != Running {
		return
	}

	t.State = Paused
}

// Resume continues a paused timer.
func (t *Timer) Resume() {
	if t == nil || t.State != Paused || t.Done() {
		return
	}

	if t.Current.StartedAt.IsZero() {
		t.Current.StartedAt = time.Now().UTC()
	}

	t.State = Running
}

// Reset restores the timer to the full session duration.
func (t *Timer) Reset() {
	if t == nil {
		return
	}

	t.State = Idle
	t.Remaining = t.Current.Duration
	t.Elapsed = 0
	t.Current.StartedAt = time.Time{}
	t.Current.CompletedAt = nil
	t.Current.Completed = false
}

// Tick advances the timer by one second when it is running.
func (t *Timer) Tick() TimerState {
	if t == nil {
		return Idle
	}

	if t.State != Running {
		return t.State
	}

	if t.Remaining <= time.Second {
		t.Remaining = 0
		t.Elapsed = t.Current.Duration
		t.State = Finished

		completedAt := time.Now().UTC()
		t.Current.CompletedAt = &completedAt
		t.Current.Completed = true

		return t.State
	}

	t.Remaining -= time.Second
	t.Elapsed += time.Second

	if t.Elapsed > t.Current.Duration {
		t.Elapsed = t.Current.Duration
	}

	return t.State
}

// Done reports whether the timer has reached zero remaining time.
func (t *Timer) Done() bool {
	return t == nil || t.Remaining == 0
}
