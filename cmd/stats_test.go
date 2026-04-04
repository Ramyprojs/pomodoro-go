package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appdb "github.com/Ramyprojs/pomodoro-go/internal/db"
	appstats "github.com/Ramyprojs/pomodoro-go/internal/stats"
	"github.com/Ramyprojs/pomodoro-go/internal/timer"
)

func TestStatsCommandJSON(t *testing.T) {
	statsHome := t.TempDir()
	prepareStatsDB(t, statsHome)

	originalNow := statsNow
	statsNow = func() time.Time {
		return time.Date(2026, 4, 4, 12, 0, 0, 0, time.Local)
	}
	t.Cleanup(func() {
		statsNow = originalNow
	})

	output, err := executeRootCommand(t, statsHome, "", "stats", "--today", "--json")
	if err != nil {
		t.Fatalf("executeRootCommand(stats json) error = %v", err)
	}

	if !strings.Contains(output, "\"today_sessions\": 2") {
		t.Fatalf("output = %q, want today's sessions in JSON", output)
	}
}

func TestStatsCommandSummary(t *testing.T) {
	statsHome := t.TempDir()
	prepareStatsDB(t, statsHome)

	originalNow := statsNow
	statsNow = func() time.Time {
		return time.Date(2026, 4, 4, 12, 0, 0, 0, time.Local)
	}
	t.Cleanup(func() {
		statsNow = originalNow
	})

	output, err := executeRootCommand(t, statsHome, "", "stats", "--week")
	if err != nil {
		t.Fatalf("executeRootCommand(stats summary) error = %v", err)
	}

	if !strings.Contains(output, "Last 7 days stats") {
		t.Fatalf("output = %q, want week label", output)
	}
	if !strings.Contains(output, "Sessions: 4") {
		t.Fatalf("output = %q, want session count", output)
	}
	if !strings.Contains(output, "\033[32mWork time:\033[0m 55m") {
		t.Fatalf("output = %q, want colored work time", output)
	}
}

func TestResolveStatsWindowRejectsConflicts(t *testing.T) {
	originalToday := statsFlagToday
	originalWeek := statsFlagWeek
	originalAll := statsFlagAll
	t.Cleanup(func() {
		statsFlagToday = originalToday
		statsFlagWeek = originalWeek
		statsFlagAll = originalAll
	})

	statsFlagToday = true
	statsFlagWeek = true
	statsFlagAll = false

	if _, err := resolveStatsWindow(); err == nil {
		t.Fatal("resolveStatsWindow() error = nil, want conflict error")
	}
}

func TestPrintStatsJSON(t *testing.T) {
	t.Parallel()

	var buffer bytes.Buffer
	if err := printStatsJSON(&buffer, appstatsFixture()); err != nil {
		t.Fatalf("printStatsJSON() error = %v", err)
	}

	if !strings.Contains(buffer.String(), "\"total_sessions\": 3") {
		t.Fatalf("output = %q, want total_sessions field", buffer.String())
	}
}

func prepareStatsDB(t *testing.T, homeDir string) {
	t.Helper()

	t.Setenv("HOME", homeDir)
	t.Setenv("APPDATA", filepath.Join(homeDir, "AppData", "Roaming"))

	database, err := appdb.OpenDB("")
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}

	sessions := []timer.Session{
		{
			ID:          100,
			Type:        timer.Work,
			Duration:    25 * time.Minute,
			StartedAt:   time.Date(2026, 4, 3, 9, 0, 0, 0, time.Local),
			CompletedAt: timePtr(time.Date(2026, 4, 3, 9, 25, 0, 0, time.Local)),
			Completed:   true,
		},
		{
			ID:          200,
			Type:        timer.ShortBreak,
			Duration:    5 * time.Minute,
			StartedAt:   time.Date(2026, 4, 3, 9, 30, 0, 0, time.Local),
			CompletedAt: timePtr(time.Date(2026, 4, 3, 9, 35, 0, 0, time.Local)),
			Completed:   true,
		},
		{
			ID:          300,
			Type:        timer.Work,
			Duration:    30 * time.Minute,
			StartedAt:   time.Date(2026, 4, 4, 10, 0, 0, 0, time.Local),
			CompletedAt: timePtr(time.Date(2026, 4, 4, 10, 30, 0, 0, time.Local)),
			Completed:   true,
		},
		{
			ID:          400,
			Type:        timer.LongBreak,
			Duration:    15 * time.Minute,
			StartedAt:   time.Date(2026, 4, 4, 10, 35, 0, 0, time.Local),
			CompletedAt: timePtr(time.Date(2026, 4, 4, 10, 50, 0, 0, time.Local)),
			Completed:   true,
		},
	}

	for _, session := range sessions {
		if err := database.SaveSession(session); err != nil {
			t.Fatalf("SaveSession(%d) error = %v", session.ID, err)
		}
	}

	if err := database.CloseDB(); err != nil {
		t.Fatalf("CloseDB() error = %v", err)
	}
}

func appstatsFixture() appstats.Stats {
	return appstats.Stats{
		TotalSessions:     3,
		TotalWorkTime:     55 * time.Minute,
		TotalBreakTime:    5 * time.Minute,
		TodaySessions:     2,
		TodayWorkTime:     30 * time.Minute,
		CurrentStreak:     2,
		BestStreak:        2,
		AverageDaily:      1.5,
		MostProductiveDay: "2026-04-04",
	}
}

func timePtr(value time.Time) *time.Time {
	return &value
}
