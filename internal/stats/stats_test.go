package stats

import (
	"math"
	"testing"
	"time"

	"github.com/Ramyprojs/pomodoro-go/internal/timer"
)

func TestCalculate(t *testing.T) {
	t.Parallel()

	originalNow := nowFunc
	nowFunc = func() time.Time {
		return time.Date(2026, 4, 4, 14, 0, 0, 0, time.UTC)
	}
	t.Cleanup(func() {
		nowFunc = originalNow
	})

	sessions := []timer.Session{
		{
			ID:          1,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 2, 9, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 2, 9, 25, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          2,
			Type:        timer.ShortBreak,
			Duration:    5 * time.Minute,
			StartedAt:   time.Date(2026, 4, 2, 9, 30, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 2, 9, 35, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          3,
			Type:        timer.Work,
			Duration:    30 * time.Minute,
			StartedAt:   time.Date(2026, 4, 3, 10, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 3, 10, 30, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          4,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 3, 11, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 3, 11, 25, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          5,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 4, 9, 25, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          6,
			Type:        timer.LongBreak,
			Duration:    15 * time.Minute,
			StartedAt:   time.Date(2026, 4, 4, 9, 30, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 4, 9, 45, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:        7,
			Type:      timer.Work,
			Duration:  50 * time.Minute,
			StartedAt: time.Date(2026, 4, 5, 9, 0, 0, 0, time.UTC),
			Completed: false,
		},
	}

	got := Calculate(sessions)

	if got.TotalSessions != 6 {
		t.Fatalf("TotalSessions = %d, want 6", got.TotalSessions)
	}
	if got.TotalWorkTime != 105*time.Minute {
		t.Fatalf("TotalWorkTime = %s, want %s", got.TotalWorkTime, 105*time.Minute)
	}
	if got.TotalBreakTime != 20*time.Minute {
		t.Fatalf("TotalBreakTime = %s, want %s", got.TotalBreakTime, 20*time.Minute)
	}
	if got.TodaySessions != 2 {
		t.Fatalf("TodaySessions = %d, want 2", got.TodaySessions)
	}
	if got.TodayWorkTime != 25*time.Minute {
		t.Fatalf("TodayWorkTime = %s, want %s", got.TodayWorkTime, 25*time.Minute)
	}
	if got.CurrentStreak != 3 {
		t.Fatalf("CurrentStreak = %d, want 3", got.CurrentStreak)
	}
	if got.BestStreak != 3 {
		t.Fatalf("BestStreak = %d, want 3", got.BestStreak)
	}
	if math.Abs(got.AverageDaily-2.0) > 0.0001 {
		t.Fatalf("AverageDaily = %f, want 2.0", got.AverageDaily)
	}
	if got.MostProductiveDay != "2026-04-03" {
		t.Fatalf("MostProductiveDay = %q, want %q", got.MostProductiveDay, "2026-04-03")
	}
}

func TestCalculateReturnsZeroValueForNoSessions(t *testing.T) {
	t.Parallel()

	got := Calculate(nil)

	if got != (Stats{}) {
		t.Fatalf("Calculate(nil) = %#v, want zero Stats", got)
	}
}

func TestCalculateCurrentStreakRequiresToday(t *testing.T) {
	t.Parallel()

	originalNow := nowFunc
	nowFunc = func() time.Time {
		return time.Date(2026, 4, 4, 14, 0, 0, 0, time.UTC)
	}
	t.Cleanup(func() {
		nowFunc = originalNow
	})

	sessions := []timer.Session{
		{
			ID:          1,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 2, 9, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 2, 9, 25, 0, 0, time.UTC)),
			Completed:   true,
		},
		{
			ID:          2,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 3, 9, 0, 0, 0, time.UTC),
			CompletedAt: timePtr(time.Date(2026, 4, 3, 9, 25, 0, 0, time.UTC)),
			Completed:   true,
		},
	}

	got := Calculate(sessions)
	if got.CurrentStreak != 0 {
		t.Fatalf("CurrentStreak = %d, want 0", got.CurrentStreak)
	}
	if got.BestStreak != 2 {
		t.Fatalf("BestStreak = %d, want 2", got.BestStreak)
	}
}

func timePtr(value time.Time) *time.Time {
	return &value
}
