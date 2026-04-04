package stats

import (
	"sort"
	"time"

	"github.com/Ramyprojs/pomodoro-go/internal/timer"
)

var nowFunc = time.Now

// Stats summarizes recorded Pomodoro sessions.
type Stats struct {
	TotalSessions     int           `json:"total_sessions"`
	TotalWorkTime     time.Duration `json:"total_work_time"`
	TotalBreakTime    time.Duration `json:"total_break_time"`
	TodaySessions     int           `json:"today_sessions"`
	TodayWorkTime     time.Duration `json:"today_work_time"`
	CurrentStreak     int           `json:"current_streak"`
	BestStreak        int           `json:"best_streak"`
	AverageDaily      float64       `json:"average_daily"`
	MostProductiveDay string        `json:"most_productive_day"`
}

// Calculate aggregates a slice of sessions into summary statistics.
func Calculate(sessions []timer.Session) Stats {
	stats := Stats{}
	if len(sessions) == 0 {
		return stats
	}

	today := dayStart(nowFunc())
	location := today.Location()

	activeDays := make(map[string]time.Time)
	workByDay := make(map[string]time.Duration)

	for _, session := range sessions {
		if session.StartedAt.IsZero() || !session.Completed {
			continue
		}

		day := dayStart(session.StartedAt.In(location))
		dayKey := day.Format(time.DateOnly)

		activeDays[dayKey] = day
		stats.TotalSessions++

		if session.Type.IsWork() {
			stats.TotalWorkTime += session.Duration
			workByDay[dayKey] += session.Duration
		} else {
			stats.TotalBreakTime += session.Duration
		}

		if day.Equal(today) {
			stats.TodaySessions++
			if session.Type.IsWork() {
				stats.TodayWorkTime += session.Duration
			}
		}
	}

	if len(activeDays) == 0 {
		return stats
	}

	stats.AverageDaily = float64(stats.TotalSessions) / float64(len(activeDays))
	stats.MostProductiveDay = productiveDay(workByDay)
	stats.BestStreak = bestStreak(activeDays)
	stats.CurrentStreak = currentStreak(activeDays, today)

	return stats
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func productiveDay(workByDay map[string]time.Duration) string {
	if len(workByDay) == 0 {
		return ""
	}

	dayKeys := make([]string, 0, len(workByDay))
	for dayKey := range workByDay {
		dayKeys = append(dayKeys, dayKey)
	}
	sort.Strings(dayKeys)

	bestDay := ""
	var bestDuration time.Duration
	for _, dayKey := range dayKeys {
		duration := workByDay[dayKey]
		if duration > bestDuration {
			bestDay = dayKey
			bestDuration = duration
		}
	}

	return bestDay
}

func bestStreak(activeDays map[string]time.Time) int {
	days := sortedDays(activeDays)
	if len(days) == 0 {
		return 0
	}

	best := 1
	current := 1

	for i := 1; i < len(days); i++ {
		if days[i].Sub(days[i-1]) == 24*time.Hour {
			current++
		} else {
			current = 1
		}

		if current > best {
			best = current
		}
	}

	return best
}

func currentStreak(activeDays map[string]time.Time, today time.Time) int {
	streak := 0
	for day := today; ; day = day.AddDate(0, 0, -1) {
		if _, ok := activeDays[day.Format(time.DateOnly)]; !ok {
			break
		}

		streak++
	}

	return streak
}

func sortedDays(activeDays map[string]time.Time) []time.Time {
	days := make([]time.Time, 0, len(activeDays))
	for _, day := range activeDays {
		days = append(days, day)
	}

	sort.Slice(days, func(i, j int) bool {
		return days[i].Before(days[j])
	})

	return days
}
