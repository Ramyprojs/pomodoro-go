package db

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/Ramyprojs/pomodoro-go/internal/timer"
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

// SaveSession stores a completed or in-progress session in the history database.
func (d *DB) SaveSession(session timer.Session) error {
	if d == nil || d.store == nil {
		return errors.New("db is not open")
	}

	id := session.ID
	if id == 0 {
		id = uint64(time.Now().UTC().UnixNano())
	}

	session.ID = id

	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	return d.store.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(sessionsBucket)
		if bucket == nil {
			return errors.New("sessions bucket missing")
		}

		return bucket.Put(sessionKey(id), payload)
	})
}

// GetAllSessions returns all persisted sessions ordered from newest to oldest.
func (d *DB) GetAllSessions() ([]timer.Session, error) {
	if d == nil || d.store == nil {
		return nil, errors.New("db is not open")
	}

	sessions := make([]timer.Session, 0)

	err := d.store.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(sessionsBucket)
		if bucket == nil {
			return errors.New("sessions bucket missing")
		}

		cursor := bucket.Cursor()
		for key, value := cursor.Last(); key != nil; key, value = cursor.Prev() {
			var session timer.Session
			if err := json.Unmarshal(value, &session); err != nil {
				return fmt.Errorf("unmarshal session: %w", err)
			}

			if session.ID == 0 {
				session.ID = keyToID(key)
			}

			sessions = append(sessions, session)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return sessions, nil
}

// GetSessionsByDate returns sessions that started on the provided date.
func (d *DB) GetSessionsByDate(date time.Time) ([]timer.Session, error) {
	sessions, err := d.GetAllSessions()
	if err != nil {
		return nil, err
	}

	filtered := make([]timer.Session, 0)
	target := date.In(date.Location())
	targetYear, targetMonth, targetDay := target.Date()

	for _, session := range sessions {
		sessionDate := session.StartedAt.In(target.Location())
		year, month, day := sessionDate.Date()
		if year == targetYear && month == targetMonth && day == targetDay {
			filtered = append(filtered, session)
		}
	}

	return filtered, nil
}

// DeleteSession removes a session from the history database by ID.
func (d *DB) DeleteSession(id uint64) error {
	if d == nil || d.store == nil {
		return errors.New("db is not open")
	}

	return d.store.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(sessionsBucket)
		if bucket == nil {
			return errors.New("sessions bucket missing")
		}

		return bucket.Delete(sessionKey(id))
	})
}

// ClearSessions removes every stored session.
func (d *DB) ClearSessions() error {
	if d == nil || d.store == nil {
		return errors.New("db is not open")
	}

	return d.store.Update(func(tx *bolt.Tx) error {
		if err := tx.DeleteBucket(sessionsBucket); err != nil && !errors.Is(err, bolt.ErrBucketNotFound) {
			return fmt.Errorf("delete sessions bucket: %w", err)
		}

		if _, err := tx.CreateBucketIfNotExists(sessionsBucket); err != nil {
			return fmt.Errorf("recreate sessions bucket: %w", err)
		}

		return nil
	})
}

// PruneSessions deletes the oldest sessions beyond the newest keepLast entries.
func (d *DB) PruneSessions(keepLast int) error {
	if d == nil || d.store == nil {
		return errors.New("db is not open")
	}

	if keepLast <= 0 {
		return d.ClearSessions()
	}

	return d.store.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(sessionsBucket)
		if bucket == nil {
			return errors.New("sessions bucket missing")
		}

		cursor := bucket.Cursor()
		count := bucket.Stats().KeyN
		toDelete := count - keepLast
		if toDelete <= 0 {
			return nil
		}

		for key, _ := cursor.First(); key != nil && toDelete > 0; key, _ = cursor.Next() {
			keyCopy := append([]byte(nil), key...)
			if err := bucket.Delete(keyCopy); err != nil {
				return fmt.Errorf("delete pruned session: %w", err)
			}
			toDelete--
		}

		return nil
	})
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

func sessionKey(id uint64) []byte {
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, id)
	return key
}

func keyToID(key []byte) uint64 {
	if len(key) != 8 {
		return 0
	}

	return binary.BigEndian.Uint64(key)
}
