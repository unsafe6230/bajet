package apitoken

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"bajet/internal/platform/database"
)

func openTestDB(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "apitoken.db"), true)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, statement := range []string{
		`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
		 VALUES ('usr_pair', 'pair', 'Pair', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
		 VALUES ('bud_pair', 'Rumah', 'IDR', 'Asia/Jakarta', '2026-01', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budget_members (budget_id, user_id, role, created_at)
		 VALUES (1, 1, 'owner', '2026-01-01T00:00:00Z')`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	return db
}

func TestPairingCodeIsStoredAsHash(t *testing.T) {
	db := openTestDB(t)
	service := NewServiceWithClock(NewSQLRepository(db.DB), testClock(t)).WithBudgets(fixedBudget{})
	created, err := service.CreatePairing(context.Background(), 1, PairingRequest{
		Platform: PlatformDesktop,
	})
	if err != nil {
		t.Fatalf("create pairing: %v", err)
	}
	var stored string
	if err := db.QueryRow(
		`SELECT code_hash FROM device_pairings WHERE user_id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read hash: %v", err)
	}
	if stored == created.Code || stored != hashPairingCode(created.Code) {
		t.Fatalf("stored %q equals code %q or is not the hash", stored, created.Code)
	}
}

func TestTouchIsThrottledUnderConcurrentRequests(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	service := NewServiceWithClock(NewSQLRepository(db.DB), func() time.Time { return now })
	ctx := context.Background()
	created, err := service.Create(ctx, 1, CreateRequest{Name: "Laptop", Platform: PlatformDesktop})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	var wait sync.WaitGroup
	for index := 0; index < 8; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := service.Authenticate(ctx, created.Token, "10.0.0.8"); err != nil {
				t.Errorf("authenticate: %v", err)
			}
		}()
	}
	wait.Wait()

	tokens, err := service.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tokens) != 1 || tokens[0].LastUsedAt == nil {
		t.Fatalf("tokens=%+v", tokens)
	}
	if !tokens[0].LastUsedAt.Equal(now) || tokens[0].LastIP != "10.0.0.8" {
		t.Fatalf("touch=%v ip=%q", tokens[0].LastUsedAt, tokens[0].LastIP)
	}
}
