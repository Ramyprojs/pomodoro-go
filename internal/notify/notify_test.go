package notify

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ramyprojs/pomodoro-go/internal/config"
)

func TestNotifySessionStartSendsNotificationWhenEnabled(t *testing.T) {
	prepareNotifyConfig(t, true)

	var called bool
	var title string
	var message string

	originalSend := sendNotification
	originalStderr := stderr
	sendNotification = func(gotTitle, gotMessage string, icon any) error {
		called = true
		title = gotTitle
		message = gotMessage
		return nil
	}
	stderr = &bytes.Buffer{}
	t.Cleanup(func() {
		sendNotification = originalSend
		stderr = originalStderr
	})

	if err := NotifySessionStart("Work"); err != nil {
		t.Fatalf("NotifySessionStart() error = %v", err)
	}

	if !called {
		t.Fatal("notification function was not called")
	}
	if title != "Session started" {
		t.Fatalf("title = %q, want %q", title, "Session started")
	}
	if message != "Work session started." {
		t.Fatalf("message = %q, want %q", message, "Work session started.")
	}
}

func TestNotifySessionEndSkipsWhenDisabled(t *testing.T) {
	prepareNotifyConfig(t, false)

	originalSend := sendNotification
	sendNotification = func(title, message string, icon any) error {
		t.Fatal("sendNotification should not be called when notifications are disabled")
		return nil
	}
	t.Cleanup(func() {
		sendNotification = originalSend
	})

	if err := NotifySessionEnd("Break"); err != nil {
		t.Fatalf("NotifySessionEnd() error = %v", err)
	}
}

func TestNotifySessionLogsAndContinuesOnFailure(t *testing.T) {
	prepareNotifyConfig(t, true)

	originalSend := sendNotification
	originalStderr := stderr
	var logBuffer bytes.Buffer
	sendNotification = func(title, message string, icon any) error {
		return errors.New("desktop service unavailable")
	}
	stderr = &logBuffer
	t.Cleanup(func() {
		sendNotification = originalSend
		stderr = originalStderr
	})

	if err := NotifySessionEnd("Work"); err != nil {
		t.Fatalf("NotifySessionEnd() error = %v, want nil", err)
	}

	if !strings.Contains(logBuffer.String(), "desktop service unavailable") {
		t.Fatalf("stderr = %q, want logged notification error", logBuffer.String())
	}
}

func prepareNotifyConfig(t *testing.T, enabled bool) {
	t.Helper()

	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("APPDATA", filepath.Join(homeDir, "AppData", "Roaming"))

	cfg := config.DefaultConfig()
	cfg.NotifyEnabled = enabled
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
}
