package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()

	if cfg.WorkDuration != 25 {
		t.Fatalf("WorkDuration = %d, want 25", cfg.WorkDuration)
	}
	if cfg.ShortBreak != 5 {
		t.Fatalf("ShortBreak = %d, want 5", cfg.ShortBreak)
	}
	if cfg.LongBreak != 15 {
		t.Fatalf("LongBreak = %d, want 15", cfg.LongBreak)
	}
	if cfg.RoundsBeforeLong != 4 {
		t.Fatalf("RoundsBeforeLong = %d, want 4", cfg.RoundsBeforeLong)
	}
	if cfg.MaxHistory != 500 {
		t.Fatalf("MaxHistory = %d, want 500", cfg.MaxHistory)
	}
	if !cfg.NotifyEnabled {
		t.Fatal("NotifyEnabled = false, want true")
	}
	if !cfg.NotifySound {
		t.Fatal("NotifySound = false, want true")
	}
}

func TestLoadCreatesDefaultConfig(t *testing.T) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)
	t.Setenv("APPDATA", filepath.Join(tempHome, "AppData", "Roaming"))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.WorkDuration != 25 {
		t.Fatalf("WorkDuration = %d, want 25", cfg.WorkDuration)
	}

	path, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	if !strings.Contains(string(data), "work_duration: 25") {
		t.Fatalf("config file = %q, want default YAML", string(data))
	}
}

func TestSavePersistsConfig(t *testing.T) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)
	t.Setenv("APPDATA", filepath.Join(tempHome, "AppData", "Roaming"))

	cfg := DefaultConfig()
	cfg.WorkDuration = 50
	cfg.AutoStartBreaks = true

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.WorkDuration != 50 {
		t.Fatalf("loaded.WorkDuration = %d, want 50", loaded.WorkDuration)
	}
	if !loaded.AutoStartBreaks {
		t.Fatal("loaded.AutoStartBreaks = false, want true")
	}
}

func TestAppDirForOS(t *testing.T) {
	t.Parallel()

	unixDir, err := appDirForOS("darwin", "/Users/tester", "")
	if err != nil {
		t.Fatalf("appDirForOS(darwin) error = %v", err)
	}

	if unixDir != filepath.Join("/Users/tester", ".pomodoro-go") {
		t.Fatalf("unixDir = %q, want %q", unixDir, filepath.Join("/Users/tester", ".pomodoro-go"))
	}

	windowsDir, err := appDirForOS("windows", `C:\Users\tester`, `C:\Users\tester\AppData\Roaming`)
	if err != nil {
		t.Fatalf("appDirForOS(windows) error = %v", err)
	}

	if windowsDir != filepath.Join(`C:\Users\tester\AppData\Roaming`, "pomodoro-go") {
		t.Fatalf("windowsDir = %q, want %q", windowsDir, filepath.Join(`C:\Users\tester\AppData\Roaming`, "pomodoro-go"))
	}
}
