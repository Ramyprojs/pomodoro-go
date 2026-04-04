package notify

import (
	"fmt"
	"io"
	"os"

	"github.com/Ramyprojs/pomodoro-go/internal/config"
	"github.com/gen2brain/beeep"
)

var (
	sendNotification           = beeep.Notify
	stderr           io.Writer = os.Stderr
)

// NotifySessionEnd sends a best-effort desktop notification for a completed session.
func NotifySessionEnd(sessionType string) error {
	return notifySession("Session complete", fmt.Sprintf("%s session finished.", sessionType))
}

// NotifySessionStart sends a best-effort desktop notification for a started session.
func NotifySessionStart(sessionType string) error {
	return notifySession("Session started", fmt.Sprintf("%s session started.", sessionType))
}

func notifySession(title, message string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if !cfg.NotifyEnabled {
		return nil
	}

	if err := sendNotification(title, message, ""); err != nil {
		_, _ = fmt.Fprintf(stderr, "notification error: %v\n", err)
		return nil
	}

	return nil
}
