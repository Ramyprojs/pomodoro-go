package cmd

import (
	"path/filepath"
	"testing"

	appconfig "github.com/Ramyprojs/pomodoro-go/internal/config"
)

func TestStartCommandAppliesOverrides(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("APPDATA", filepath.Join(homeDir, "AppData", "Roaming"))

	cfg := appconfig.DefaultConfig()
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	originalRun := runTUIWithConfig
	runTUIWithConfig = func(cfg appconfig.Config) error {
		if cfg.WorkDuration != 50 {
			t.Fatalf("WorkDuration = %d, want 50", cfg.WorkDuration)
		}
		if cfg.ShortBreak != 10 {
			t.Fatalf("ShortBreak = %d, want 10", cfg.ShortBreak)
		}
		if cfg.LongBreak != 20 {
			t.Fatalf("LongBreak = %d, want 20", cfg.LongBreak)
		}
		if cfg.NotifyEnabled {
			t.Fatal("NotifyEnabled = true, want false")
		}
		return nil
	}
	t.Cleanup(func() {
		runTUIWithConfig = originalRun
	})

	if _, err := executeRootCommand(t, homeDir, "", "start", "--work", "50", "--short", "10", "--long", "20", "--no-notify"); err != nil {
		t.Fatalf("executeRootCommand(start) error = %v", err)
	}
}

func TestRootCommandDefaultsToStart(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("APPDATA", filepath.Join(homeDir, "AppData", "Roaming"))

	cfg := appconfig.DefaultConfig()
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	originalRun := runTUIWithConfig
	called := false
	runTUIWithConfig = func(cfg appconfig.Config) error {
		called = true
		return nil
	}
	t.Cleanup(func() {
		runTUIWithConfig = originalRun
	})

	if _, err := executeRootCommand(t, homeDir, ""); err != nil {
		t.Fatalf("executeRootCommand(root default) error = %v", err)
	}

	if !called {
		t.Fatal("runTUIWithConfig was not called for root default command")
	}
}
