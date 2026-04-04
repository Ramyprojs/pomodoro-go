package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	appdb "github.com/Ramyprojs/pomodoro-go/internal/db"
	appstats "github.com/Ramyprojs/pomodoro-go/internal/stats"
	"github.com/Ramyprojs/pomodoro-go/internal/timer"
	"github.com/spf13/cobra"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorBlue   = "\033[34m"
	colorYellow = "\033[33m"
)

var statsNow = time.Now

type statsWindow string

const (
	statsWindowToday statsWindow = "today"
	statsWindowWeek  statsWindow = "week"
	statsWindowAll   statsWindow = "all"
)

var (
	statsFlagToday bool
	statsFlagWeek  bool
	statsFlagAll   bool
	statsFlagJSON  bool
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show Pomodoro statistics",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		window, err := resolveStatsWindow()
		if err != nil {
			return err
		}

		sessions, err := loadSessionsForWindow(window)
		if err != nil {
			return err
		}

		result := appstats.Calculate(sessions)
		if statsFlagJSON {
			return printStatsJSON(cmd.OutOrStdout(), result)
		}

		return printStatsSummary(cmd.OutOrStdout(), window, result)
	},
}

func init() {
	statsCmd.Flags().BoolVar(&statsFlagToday, "today", false, "Show today's stats")
	statsCmd.Flags().BoolVar(&statsFlagWeek, "week", false, "Show stats for the last 7 days")
	statsCmd.Flags().BoolVar(&statsFlagAll, "all", false, "Show all-time stats")
	statsCmd.Flags().BoolVar(&statsFlagJSON, "json", false, "Output raw JSON")
	rootCmd.AddCommand(statsCmd)
}

func resolveStatsWindow() (statsWindow, error) {
	selected := 0
	window := statsWindowAll

	if statsFlagToday {
		selected++
		window = statsWindowToday
	}
	if statsFlagWeek {
		selected++
		window = statsWindowWeek
	}
	if statsFlagAll {
		selected++
		window = statsWindowAll
	}

	if selected > 1 {
		return "", errors.New("choose only one of --today, --week, or --all")
	}

	return window, nil
}

func loadSessionsForWindow(window statsWindow) ([]timer.Session, error) {
	database, err := appdb.OpenDB("")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = database.CloseDB()
	}()

	sessions, err := database.GetAllSessions()
	if err != nil {
		return nil, err
	}

	now := statsNow().In(time.Local)
	switch window {
	case statsWindowToday:
		return filterSessionsByDateRange(sessions, dayStart(now), dayStart(now).Add(24*time.Hour)), nil
	case statsWindowWeek:
		start := dayStart(now).AddDate(0, 0, -6)
		end := dayStart(now).Add(24 * time.Hour)
		return filterSessionsByDateRange(sessions, start, end), nil
	default:
		return sessions, nil
	}
}

func filterSessionsByDateRange(sessions []timer.Session, start, end time.Time) []timer.Session {
	filtered := make([]timer.Session, 0)
	for _, session := range sessions {
		if session.StartedAt.IsZero() {
			continue
		}

		sessionTime := session.StartedAt.In(start.Location())
		if !sessionTime.Before(start) && sessionTime.Before(end) {
			filtered = append(filtered, session)
		}
	}

	return filtered
}

func printStatsJSON(w io.Writer, stats appstats.Stats) error {
	payload, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal stats json: %w", err)
	}

	_, err = fmt.Fprintln(w, string(payload))
	return err
}

func printStatsSummary(w io.Writer, window statsWindow, stats appstats.Stats) error {
	_, err := fmt.Fprintf(
		w,
		"%s stats\nSessions: %d\n%sWork time:%s %s\n%sBreak time:%s %s\nToday sessions: %d\nToday focus: %s\n%sCurrent streak:%s %d\n%sBest streak:%s %d\nAverage daily: %.2f\nMost productive day: %s\n",
		windowLabel(window),
		stats.TotalSessions,
		colorGreen,
		colorReset,
		formatDuration(stats.TotalWorkTime),
		colorBlue,
		colorReset,
		formatDuration(stats.TotalBreakTime),
		stats.TodaySessions,
		formatDuration(stats.TodayWorkTime),
		colorYellow,
		colorReset,
		stats.CurrentStreak,
		colorYellow,
		colorReset,
		stats.BestStreak,
		stats.AverageDaily,
		emptyFallback(stats.MostProductiveDay, "n/a"),
	)
	return err
}

func windowLabel(window statsWindow) string {
	switch window {
	case statsWindowToday:
		return "Today"
	case statsWindowWeek:
		return "Last 7 days"
	default:
		return "All-time"
	}
}

func formatDuration(value time.Duration) string {
	if value <= 0 {
		return "0m"
	}

	hours := int(value / time.Hour)
	minutes := int((value % time.Hour) / time.Minute)
	if hours == 0 {
		return fmt.Sprintf("%dm", minutes)
	}

	return fmt.Sprintf("%dh%02dm", hours, minutes)
}

func dayStart(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}

func emptyFallback(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
