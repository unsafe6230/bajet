// Package sessionstore implements fiber.Storage on top of SQLite so web
// sessions survive a restart without a separate key-value service.
package sessionstore

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"bajet/internal/platform/clock"
)

const (
	janitorInterval = 10 * time.Minute
	timeLayout      = time.RFC3339
)

// Store keeps session blobs in the sessions table with an absolute expiry.
type Store struct {
	db      *sql.DB
	now     func() time.Time
	stop    chan struct{}
	once    sync.Once
	stopped bool
}

func New(db *sql.DB) *Store {
	return NewWithClock(db, clock.System)
}

func NewWithClock(db *sql.DB, now func() time.Time) *Store {
	store := &Store{db: db, now: now, stop: make(chan struct{})}
	go store.janitor()
	return store
}

func (s *Store) Get(key string) ([]byte, error) {
	return s.GetWithContext(context.Background(), key)
}

func (s *Store) GetWithContext(ctx context.Context, key string) ([]byte, error) {
	if key == "" {
		return nil, nil
	}
	var value []byte
	var expiresAt string
	err := s.db.QueryRowContext(ctx,
		"SELECT value, expires_at FROM sessions WHERE key = ?", key,
	).Scan(&value, &expiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("session get: %w", err)
	}
	if !s.now().Before(parseExpiry(expiresAt)) {
		_ = s.DeleteWithContext(ctx, key)
		return nil, nil
	}
	return value, nil
}

func (s *Store) Set(key string, val []byte, exp time.Duration) error {
	return s.SetWithContext(context.Background(), key, val, exp)
}

func (s *Store) SetWithContext(
	ctx context.Context,
	key string,
	val []byte,
	exp time.Duration,
) error {
	if key == "" || len(val) == 0 {
		return nil
	}
	expiresAt := s.now().Add(expiration(exp)).UTC().Format(timeLayout)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (key, value, expires_at) VALUES (?, ?, ?)
		 ON CONFLICT (key) DO UPDATE SET value = excluded.value, expires_at = excluded.expires_at`,
		key, val, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("session set: %w", err)
	}
	return nil
}

func (s *Store) Delete(key string) error {
	return s.DeleteWithContext(context.Background(), key)
}

func (s *Store) DeleteWithContext(ctx context.Context, key string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE key = ?", key); err != nil {
		return fmt.Errorf("session delete: %w", err)
	}
	return nil
}

func (s *Store) Reset() error {
	return s.ResetWithContext(context.Background())
}

func (s *Store) ResetWithContext(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sessions"); err != nil {
		return fmt.Errorf("session reset: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	s.once.Do(func() {
		s.stopped = true
		close(s.stop)
	})
	return nil
}

// Ping reports whether the sessions table is reachable; readiness uses it.
func (s *Store) Ping(ctx context.Context) error {
	var one int
	if err := s.db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return fmt.Errorf("session store: %w", err)
	}
	return nil
}

// Prune deletes every expired session and reports how many rows went away.
func (s *Store) Prune(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?",
		s.now().UTC().Format(timeLayout))
	if err != nil {
		return 0, fmt.Errorf("session prune: %w", err)
	}
	return result.RowsAffected()
}

func (s *Store) janitor() {
	ticker := time.NewTicker(janitorInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			_, _ = s.Prune(context.Background())
		case <-s.stop:
			return
		}
	}
}

func expiration(exp time.Duration) time.Duration {
	if exp <= 0 {
		return 100 * 365 * 24 * time.Hour
	}
	return exp
}

func parseExpiry(raw string) time.Time {
	parsed, err := time.Parse(timeLayout, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
