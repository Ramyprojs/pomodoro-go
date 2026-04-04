package timer

// PomodoroSequence tracks the next session type in a Pomodoro cycle.
type PomodoroSequence struct {
	currentRound     int
	lastType         SessionType
	roundsBeforeLong int
	started          bool
}

// NewPomodoroSequence creates a Pomodoro sequence tracker.
func NewPomodoroSequence(roundsBeforeLong int) *PomodoroSequence {
	if roundsBeforeLong <= 0 {
		roundsBeforeLong = 4
	}

	return &PomodoroSequence{
		currentRound:     1,
		roundsBeforeLong: roundsBeforeLong,
	}
}

// Next advances the sequence and returns the next session type.
func (p *PomodoroSequence) Next() SessionType {
	if p == nil {
		return Work
	}

	if !p.started {
		p.started = true
		p.lastType = Work
		return Work
	}

	switch p.lastType {
	case Work:
		if p.currentRound >= p.roundsBeforeLong {
			p.lastType = LongBreak
			return LongBreak
		}

		p.lastType = ShortBreak
		return ShortBreak
	case ShortBreak:
		p.currentRound++
		p.lastType = Work
		return Work
	case LongBreak:
		p.currentRound = 1
		p.lastType = Work
		return Work
	default:
		p.lastType = Work
		if p.currentRound <= 0 {
			p.currentRound = 1
		}
		return Work
	}
}

// CurrentRound returns the current work round number.
func (p *PomodoroSequence) CurrentRound() int {
	if p == nil || p.currentRound <= 0 {
		return 1
	}

	return p.currentRound
}
