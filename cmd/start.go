package cmd

import (
	"fmt"

	appconfig "github.com/Ramyprojs/pomodoro-go/internal/config"
	appui "github.com/Ramyprojs/pomodoro-go/internal/ui"
	"github.com/spf13/cobra"
)

var (
	startWorkMinutes  int
	startShortMinutes int
	startLongMinutes  int
	startNoNotify     bool
	runTUIWithConfig  = appui.RunWithConfig
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the Pomodoro TUI",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStartCommand()
	},
}

func init() {
	startCmd.Flags().IntVar(&startWorkMinutes, "work", 0, "Override the work duration in minutes for this run")
	startCmd.Flags().IntVar(&startShortMinutes, "short", 0, "Override the short break duration in minutes for this run")
	startCmd.Flags().IntVar(&startLongMinutes, "long", 0, "Override the long break duration in minutes for this run")
	startCmd.Flags().BoolVar(&startNoNotify, "no-notify", false, "Disable desktop notifications for this run")
	rootCmd.AddCommand(startCmd)
}

func runStartCommand() error {
	cfg, err := appconfig.Load()
	if err != nil {
		return err
	}

	if err := applyStartOverrides(cfg); err != nil {
		return err
	}

	return runTUIWithConfig(*cfg)
}

func applyStartOverrides(cfg *appconfig.Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if startWorkMinutes < 0 || startShortMinutes < 0 || startLongMinutes < 0 {
		return fmt.Errorf("duration overrides must be zero or greater")
	}

	if startWorkMinutes > 0 {
		cfg.WorkDuration = startWorkMinutes
	}
	if startShortMinutes > 0 {
		cfg.ShortBreak = startShortMinutes
	}
	if startLongMinutes > 0 {
		cfg.LongBreak = startLongMinutes
	}
	if startNoNotify {
		cfg.NotifyEnabled = false
	}

	return nil
}
