package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	bolt "go.etcd.io/bbolt"
)

var (
	sessionsBucket = []byte("sessions")
	statsBucket    = []byte("stats")
)

// DB wraps the Bolt database used for local Pomodoro persistence.
type DB struct {
	store *bolt.DB
	path  string
}

// DefaultPath returns the default on-disk path for the history database.
func DefaultPath() (string, error) {
	baseDir, err := appDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(baseDir, "history.db"), nil
}

// OpenDB opens the Pomodoro history database and ensures required buckets exist.
func OpenDB(path string) (*DB, error) {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return nil, err
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	store, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	database := &DB{
		store: store,
		path:  path,
	}

	if err := database.store.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(sessionsBucket); err != nil {
			return fmt.Errorf("create sessions bucket: %w", err)
		}

		if _, err := tx.CreateBucketIfNotExists(statsBucket); err != nil {
			return fmt.Errorf("create stats bucket: %w", err)
		}

		return nil
	}); err != nil {
		_ = store.Close()
		return nil, err
	}

	return database, nil
}

// CloseDB closes the underlying Bolt database.
func (d *DB) CloseDB() error {
	if d == nil || d.store == nil {
		return nil
	}

	return d.store.Close()
}

func appDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = filepath.Join(homeDir, "AppData", "Roaming")
		}

		if appData == "" {
			return "", errors.New("resolve APPDATA directory")
		}

		return filepath.Join(appData, "pomodoro-go"), nil
	}

	return filepath.Join(homeDir, ".pomodoro-go"), nil
}
