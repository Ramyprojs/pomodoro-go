package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	appconfig "github.com/Ramyprojs/pomodoro-go/internal/config"
)

func TestConfigShowCommand(t *testing.T) {
	configHome := prepareConfigEnv(t)

	output, err := executeRootCommand(t, configHome, "", "config", "show")
	if err != nil {
		t.Fatalf("executeRootCommand(show) error = %v", err)
	}

	if !strings.Contains(output, "work_duration: 25") {
		t.Fatalf("output = %q, want default YAML", output)
	}
}

func TestConfigSetCommand(t *testing.T) {
	configHome := prepareConfigEnv(t)

	if _, err := executeRootCommand(t, configHome, "", "config", "set", "work_duration", "50"); err != nil {
		t.Fatalf("executeRootCommand(set) error = %v", err)
	}

	cfg, err := appconfig.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.WorkDuration != 50 {
		t.Fatalf("cfg.WorkDuration = %d, want 50", cfg.WorkDuration)
	}
}

func TestConfigResetCommand(t *testing.T) {
	configHome := prepareConfigEnv(t)

	cfg := appconfig.DefaultConfig()
	cfg.WorkDuration = 45
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	output, err := executeRootCommand(t, configHome, "y\n", "config", "reset")
	if err != nil {
		t.Fatalf("executeRootCommand(reset) error = %v", err)
	}

	if !strings.Contains(output, "config reset to defaults") {
		t.Fatalf("output = %q, want reset confirmation", output)
	}

	loaded, err := appconfig.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.WorkDuration != 25 {
		t.Fatalf("loaded.WorkDuration = %d, want 25", loaded.WorkDuration)
	}
}

func TestConfigResetCommandCancelled(t *testing.T) {
	configHome := prepareConfigEnv(t)

	output, err := executeRootCommand(t, configHome, "n\n", "config", "reset")
	if err != nil {
		t.Fatalf("executeRootCommand(reset cancelled) error = %v", err)
	}

	if !strings.Contains(output, "reset cancelled") {
		t.Fatalf("output = %q, want cancellation message", output)
	}
}

func executeRootCommand(t *testing.T, homeDir, input string, args ...string) (string, error) {
	t.Helper()

	t.Setenv("HOME", homeDir)
	t.Setenv("APPDATA", filepath.Join(homeDir, "AppData", "Roaming"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetIn(strings.NewReader(input))
	rootCmd.SetArgs(args)
	showVersion = false
	statsFlagToday = false
	statsFlagWeek = false
	statsFlagAll = false
	statsFlagJSON = false
	startWorkMinutes = 0
	startShortMinutes = 0
	startLongMinutes = 0
	startNoNotify = false

	err := rootCmd.Execute()
	output := stdout.String()
	if stderr.Len() > 0 {
		output += stderr.String()
	}

	return output, err
}

func prepareConfigEnv(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}
