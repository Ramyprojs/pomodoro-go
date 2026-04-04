package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Ramyprojs/pomodoro-go/internal/timer"
)

func TestSaveSessionAndGetAllSessions(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	older := timer.Session{
		ID:        100,
		Type:      timer.Work,
		Duration:  25 * time.Minute,
		StartedAt: time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
	}
	newer := timer.Session{
		ID:        200,
		Type:      timer.ShortBreak,
		Duration:  5 * time.Minute,
		StartedAt: time.Date(2026, 4, 4, 9, 30, 0, 0, time.UTC),
	}

	if err := database.SaveSession(older); err != nil {
		t.Fatalf("SaveSession(older) error = %v", err)
	}

	if err := database.SaveSession(newer); err != nil {
		t.Fatalf("SaveSession(newer) error = %v", err)
	}

	sessions, err := database.GetAllSessions()
	if err != nil {
		t.Fatalf("GetAllSessions() error = %v", err)
	}

	if len(sessions) != 2 {
		t.Fatalf("len(GetAllSessions()) = %d, want 2", len(sessions))
	}

	if sessions[0].ID != newer.ID {
		t.Fatalf("sessions[0].ID = %d, want %d", sessions[0].ID, newer.ID)
	}

	if sessions[1].ID != older.ID {
		t.Fatalf("sessions[1].ID = %d, want %d", sessions[1].ID, older.ID)
	}
}

func TestGetSessionsByDate(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	sessions := []timer.Session{
		{
			ID:        101,
			Type:      timer.Work,
			Duration:  25 * time.Minute,
			StartedAt: time.Date(2026, 4, 3, 9, 0, 0, 0, time.UTC),
		},
		{
			ID:        102,
			Type:      timer.ShortBreak,
			Duration:  5 * time.Minute,
			StartedAt: time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC),
		},
		{
			ID:        103,
			Type:      timer.Work,
			Duration:  25 * time.Minute,
			StartedAt: time.Date(2026, 4, 4, 11, 0, 0, 0, time.UTC),
		},
	}

	for _, session := range sessions {
		if err := database.SaveSession(session); err != nil {
			t.Fatalf("SaveSession(%d) error = %v", session.ID, err)
		}
	}

	filtered, err := database.GetSessionsByDate(time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("GetSessionsByDate() error = %v", err)
	}

	if len(filtered) != 2 {
		t.Fatalf("len(GetSessionsByDate()) = %d, want 2", len(filtered))
	}

	if filtered[0].ID != 103 {
		t.Fatalf("filtered[0].ID = %d, want 103", filtered[0].ID)
	}

	if filtered[1].ID != 102 {
		t.Fatalf("filtered[1].ID = %d, want 102", filtered[1].ID)
	}
}

func TestSaveSessionAutoAssignsID(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	session := timer.Session{
		Type:      timer.Work,
		Duration:  15 * time.Minute,
		StartedAt: time.Date(2026, 4, 4, 12, 0, 0, 0, time.UTC),
	}

	if err := database.SaveSession(session); err != nil {
		t.Fatalf("SaveSession() error = %v", err)
	}

	sessions, err := database.GetAllSessions()
	if err != nil {
		t.Fatalf("GetAllSessions() error = %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("len(GetAllSessions()) = %d, want 1", len(sessions))
	}

	if sessions[0].ID == 0 {
		t.Fatal("sessions[0].ID = 0, want non-zero value")
	}
}

func TestDeleteSession(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	first := timer.Session{ID: 111, Type: timer.Work, Duration: 25 * time.Minute, StartedAt: time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)}
	second := timer.Session{ID: 222, Type: timer.ShortBreak, Duration: 5 * time.Minute, StartedAt: time.Date(2026, 4, 4, 9, 30, 0, 0, time.UTC)}

	if err := database.SaveSession(first); err != nil {
		t.Fatalf("SaveSession(first) error = %v", err)
	}

	if err := database.SaveSession(second); err != nil {
		t.Fatalf("SaveSession(second) error = %v", err)
	}

	if err := database.DeleteSession(first.ID); err != nil {
		t.Fatalf("DeleteSession() error = %v", err)
	}

	sessions, err := database.GetAllSessions()
	if err != nil {
		t.Fatalf("GetAllSessions() error = %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("len(GetAllSessions()) = %d, want 1", len(sessions))
	}

	if sessions[0].ID != second.ID {
		t.Fatalf("sessions[0].ID = %d, want %d", sessions[0].ID, second.ID)
	}
}

func TestClearSessions(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	for _, session := range []timer.Session{
		{ID: 1, Type: timer.Work, Duration: 25 * time.Minute, StartedAt: time.Date(2026, 4, 4, 8, 0, 0, 0, time.UTC)},
		{ID: 2, Type: timer.ShortBreak, Duration: 5 * time.Minute, StartedAt: time.Date(2026, 4, 4, 8, 30, 0, 0, time.UTC)},
	} {
		if err := database.SaveSession(session); err != nil {
			t.Fatalf("SaveSession(%d) error = %v", session.ID, err)
		}
	}

	if err := database.ClearSessions(); err != nil {
		t.Fatalf("ClearSessions() error = %v", err)
	}

	sessions, err := database.GetAllSessions()
	if err != nil {
		t.Fatalf("GetAllSessions() error = %v", err)
	}

	if len(sessions) != 0 {
		t.Fatalf("len(GetAllSessions()) = %d, want 0", len(sessions))
	}
}

func TestPruneSessionsKeepsNewest(t *testing.T) {
	t.Parallel()

	database := openTestDB(t)

	for _, session := range []timer.Session{
		{ID: 100, Type: timer.Work, Duration: 25 * time.Minute, StartedAt: time.Date(2026, 4, 4, 8, 0, 0, 0, time.UTC)},
		{ID: 200, Type: timer.ShortBreak, Duration: 5 * time.Minute, StartedAt: time.Date(2026, 4, 4, 8, 30, 0, 0, time.UTC)},
		{ID: 300, Type: timer.Work, Duration: 25 * time.Minute, StartedAt: time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)},
		{ID: 400, Type: timer.ShortBreak, Duration: 5 * time.Minute, StartedAt: time.Date(2026, 4, 4, 9, 30, 0, 0, time.UTC)},
	} {
		if err := database.SaveSession(session); err != nil {
			t.Fatalf("SaveSession(%d) error = %v", session.ID, err)
		}
	}

	if err := database.PruneSessions(2); err != nil {
		t.Fatalf("PruneSessions() error = %v", err)
	}

	sessions, err := database.GetAllSessions()
	if err != nil {
		t.Fatalf("GetAllSessions() error = %v", err)
	}

	if len(sessions) != 2 {
		t.Fatalf("len(GetAllSessions()) = %d, want 2", len(sessions))
	}

	if sessions[0].ID != 400 {
		t.Fatalf("sessions[0].ID = %d, want 400", sessions[0].ID)
	}

	if sessions[1].ID != 300 {
		t.Fatalf("sessions[1].ID = %d, want 300", sessions[1].ID)
	}
}

func openTestDB(t *testing.T) *DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "history.db")
	database, err := OpenDB(dbPath)
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}

	t.Cleanup(func() {
		if err := database.CloseDB(); err != nil {
			t.Fatalf("CloseDB() error = %v", err)
		}
	})

	return database
}
