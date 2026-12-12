package sessionstore

import (
	"context"
	"testing"
	"time"

	"bajet/internal/platform/database"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.OpenFile(t.TempDir()+"/bajet.db", true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := New(db.DB)
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestSetAndGetRoundTrip(t *testing.T) {
	store := newStore(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store.now = func() time.Time { return now }

	if err := store.Set("session-1", []byte("payload"), time.Hour); err != nil {
		t.Fatalf("set: %v", err)
	}
	value, err := store.Get("session-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(value) != "payload" {
		t.Fatalf("value=%q", value)
	}
}

func TestExpiredSessionIsDropped(t *testing.T) {
	store := newStore(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store.now = func() time.Time { return now }

	if err := store.Set("session-2", []byte("payload"), time.Minute); err != nil {
		t.Fatalf("set: %v", err)
	}
	now = now.Add(2 * time.Minute)

	value, err := store.Get("session-2")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value != nil {
		t.Fatalf("expired session still visible: %q", value)
	}
}

func TestPruneRemovesOnlyExpiredRows(t *testing.T) {
	store := newStore(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store.now = func() time.Time { return now }

	if err := store.Set("live", []byte("a"), time.Hour); err != nil {
		t.Fatalf("set live: %v", err)
	}
	if err := store.Set("gone", []byte("b"), time.Minute); err != nil {
		t.Fatalf("set gone: %v", err)
	}
	now = now.Add(2 * time.Minute)

	removed, err := store.Prune(context.Background())
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed=%d, want 1", removed)
	}
	if _, err := store.Get("live"); err != nil {
		t.Fatalf("get live: %v", err)
	}
}

func TestResetDeletesEverything(t *testing.T) {
	store := newStore(t)
	if err := store.Set("a", []byte("1"), time.Hour); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := store.Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	rows, err := store.Prune(context.Background())
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if rows != 0 {
		t.Fatalf("rows after reset=%d", rows)
	}
	if err := store.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
