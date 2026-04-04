package timer

import "testing"

func TestPomodoroSequenceFullCycle(t *testing.T) {
	t.Parallel()

	sequence := NewPomodoroSequence(4)

	tests := []struct {
		name      string
		wantType  SessionType
		wantRound int
	}{
		{name: "round 1 work", wantType: Work, wantRound: 1},
		{name: "round 1 short break", wantType: ShortBreak, wantRound: 1},
		{name: "round 2 work", wantType: Work, wantRound: 2},
		{name: "round 2 short break", wantType: ShortBreak, wantRound: 2},
		{name: "round 3 work", wantType: Work, wantRound: 3},
		{name: "round 3 short break", wantType: ShortBreak, wantRound: 3},
		{name: "round 4 work", wantType: Work, wantRound: 4},
		{name: "long break after round 4", wantType: LongBreak, wantRound: 4},
		{name: "reset to round 1 work", wantType: Work, wantRound: 1},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := sequence.Next(); got != tt.wantType {
				t.Fatalf("Next() = %q, want %q", got, tt.wantType)
			}

			if got := sequence.CurrentRound(); got != tt.wantRound {
				t.Fatalf("CurrentRound() = %d, want %d", got, tt.wantRound)
			}
		})
	}
}

func TestPomodoroSequenceDefaultsToFourRounds(t *testing.T) {
	t.Parallel()

	sequence := NewPomodoroSequence(0)

	if got := sequence.CurrentRound(); got != 1 {
		t.Fatalf("CurrentRound() = %d, want 1", got)
	}

	for i := 0; i < 7; i++ {
		sequence.Next()
	}

	if got := sequence.Next(); got != LongBreak {
		t.Fatalf("Next() = %q, want %q", got, LongBreak)
	}
}
