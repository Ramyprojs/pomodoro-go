package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

const configFileName = "config.yaml"

// Config contains user-configurable Pomodoro settings.
type Config struct {
	WorkDuration     int  `yaml:"work_duration"`
	ShortBreak       int  `yaml:"short_break"`
	LongBreak        int  `yaml:"long_break"`
	RoundsBeforeLong int  `yaml:"rounds_before_long"`
	AutoStartBreaks  bool `yaml:"auto_start_breaks"`
	AutoStartWork    bool `yaml:"auto_start_work"`
	MaxHistory       int  `yaml:"max_history"`
	NotifyEnabled    bool `yaml:"notify_enabled"`
	NotifySound      bool `yaml:"notify_sound"`
}

// DefaultConfig returns the built-in application defaults.
func DefaultConfig() Config {
	return Config{
		WorkDuration:     25,
		ShortBreak:       5,
		LongBreak:        15,
		RoundsBeforeLong: 4,
		AutoStartBreaks:  false,
		AutoStartWork:    false,
		MaxHistory:       500,
		NotifyEnabled:    true,
		NotifySound:      true,
	}
}

// DefaultPath returns the default path for the user config file.
func DefaultPath() (string, error) {
	baseDir, err := appDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(baseDir, configFileName), nil
}

// Load reads the current config, creating a default config file if needed.
func Load() (*Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read config: %w", err)
		}

		cfg := DefaultConfig()
		if err := cfg.Save(); err != nil {
			return nil, err
		}

		return &cfg, nil
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	cfg.applyDefaults()
	return &cfg, nil
}

// Save writes the config to the default path.
func (c *Config) Save() error {
	if c == nil {
		return errors.New("config is nil")
	}

	path, err := DefaultPath()
	if err != nil {
		return err
	}

	return c.saveToPath(path)
}

func (c *Config) saveToPath(path string) error {
	c.applyDefaults()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

func (c *Config) applyDefaults() {
	defaults := DefaultConfig()

	if c.WorkDuration <= 0 {
		c.WorkDuration = defaults.WorkDuration
	}
	if c.ShortBreak <= 0 {
		c.ShortBreak = defaults.ShortBreak
	}
	if c.LongBreak <= 0 {
		c.LongBreak = defaults.LongBreak
	}
	if c.RoundsBeforeLong <= 0 {
		c.RoundsBeforeLong = defaults.RoundsBeforeLong
	}
	if c.MaxHistory <= 0 {
		c.MaxHistory = defaults.MaxHistory
	}
}

func appDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return appDirForOS(runtime.GOOS, homeDir, os.Getenv("APPDATA"))
}

func appDirForOS(goos, homeDir, appData string) (string, error) {
	if homeDir == "" {
		return "", errors.New("resolve home directory")
	}

	if goos == "windows" {
		if appData == "" {
			appData = filepath.Join(homeDir, "AppData", "Roaming")
		}
		return filepath.Join(appData, "pomodoro-go"), nil
	}

	return filepath.Join(homeDir, ".pomodoro-go"), nil
}
