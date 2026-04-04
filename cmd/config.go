package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	appconfig "github.com/Ramyprojs/pomodoro-go/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage pomo configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Print the current configuration as YAML",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := appconfig.Load()
		if err != nil {
			return err
		}

		return writeConfigYAML(cmd.OutOrStdout(), cfg)
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Update a single configuration value",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := appconfig.Load()
		if err != nil {
			return err
		}

		key := normalizeConfigKey(args[0])
		if err := setConfigValue(cfg, key, args[1]); err != nil {
			return err
		}

		if err := cfg.Save(); err != nil {
			return err
		}

		_, err = fmt.Fprintf(cmd.OutOrStdout(), "updated %s to %s\n", key, args[1])
		return err
	},
}

var configResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset configuration to defaults",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		confirmed, err := confirmReset(cmd.InOrStdin(), cmd.OutOrStdout())
		if err != nil {
			return err
		}
		if !confirmed {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "reset cancelled")
			return err
		}

		cfg := appconfig.DefaultConfig()
		if err := cfg.Save(); err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), "config reset to defaults")
		return err
	},
}

func init() {
	configCmd.AddCommand(configShowCmd, configSetCmd, configResetCmd)
	rootCmd.AddCommand(configCmd)
}

func writeConfigYAML(w io.Writer, cfg *appconfig.Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config yaml: %w", err)
	}

	_, err = w.Write(data)
	return err
}

func confirmReset(r io.Reader, w io.Writer) (bool, error) {
	if _, err := fmt.Fprint(w, "Reset config to defaults? [y/N]: "); err != nil {
		return false, err
	}

	reader := bufio.NewReader(r)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read confirmation: %w", err)
	}

	answer := strings.TrimSpace(strings.ToLower(line))
	return answer == "y" || answer == "yes", nil
}

func setConfigValue(cfg *appconfig.Config, key, value string) error {
	switch key {
	case "work_duration":
		parsed, err := positiveInt(value)
		if err != nil {
			return fmt.Errorf("set work_duration: %w", err)
		}
		cfg.WorkDuration = parsed
	case "short_break":
		parsed, err := positiveInt(value)
		if err != nil {
			return fmt.Errorf("set short_break: %w", err)
		}
		cfg.ShortBreak = parsed
	case "long_break":
		parsed, err := positiveInt(value)
		if err != nil {
			return fmt.Errorf("set long_break: %w", err)
		}
		cfg.LongBreak = parsed
	case "rounds_before_long":
		parsed, err := positiveInt(value)
		if err != nil {
			return fmt.Errorf("set rounds_before_long: %w", err)
		}
		cfg.RoundsBeforeLong = parsed
	case "auto_start_breaks":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("set auto_start_breaks: %w", err)
		}
		cfg.AutoStartBreaks = parsed
	case "auto_start_work":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("set auto_start_work: %w", err)
		}
		cfg.AutoStartWork = parsed
	case "max_history":
		parsed, err := positiveInt(value)
		if err != nil {
			return fmt.Errorf("set max_history: %w", err)
		}
		cfg.MaxHistory = parsed
	case "notify_enabled":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("set notify_enabled: %w", err)
		}
		cfg.NotifyEnabled = parsed
	case "notify_sound":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("set notify_sound: %w", err)
		}
		cfg.NotifySound = parsed
	default:
		return fmt.Errorf("unknown config key %q", key)
	}

	return nil
}

func normalizeConfigKey(key string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(key), "-", "_"))
}

func positiveInt(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("value must be greater than zero")
	}
	return parsed, nil
}
