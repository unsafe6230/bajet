package auth

import (
	"strings"
	"sync"
	"time"
)

// Lockout counts failures per (username, client) in memory. The reason it is not
// a table: every failed login would otherwise take SQLite's single write lock,
// and a restart-forgotten counter is an acceptable trade for a two-person
// household server.
type Lockout struct {
	mu      sync.Mutex
	entries map[string]attempt
	max     int
	window  time.Duration
	now     func() time.Time
}

type attempt struct {
	failures    int
	expiresAt   time.Time
	lockedUntil time.Time
}

func NewLockout(now func() time.Time, max int, window time.Duration) *Lockout {
	return &Lockout{
		entries: make(map[string]attempt),
		max:     max,
		window:  window,
		now:     now,
	}
}

func (l *Lockout) Allowed(username, client string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := lockKey(username, client)
	entry, ok := l.entries[key]
	if !ok {
		return true
	}
	now := l.now()
	if now.Before(entry.lockedUntil) {
		return false
	}
	if !now.Before(entry.expiresAt) {
		delete(l.entries, key)
		return true
	}
	return true
}

func (l *Lockout) Failure(username, client string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := lockKey(username, client)
	now := l.now()
	entry := l.entries[key]
	if !now.Before(entry.expiresAt) {
		entry = attempt{}
	}
	entry.failures++
	entry.expiresAt = now.Add(l.window)
	if entry.failures >= l.max {
		entry.failures = 0
		entry.lockedUntil = now.Add(l.window)
	}
	l.entries[key] = entry
}

func (l *Lockout) Success(username, client string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, lockKey(username, client))
}

func lockKey(username, client string) string {
	return strings.ToLower(strings.TrimSpace(username)) + "|" + strings.TrimSpace(client)
}
