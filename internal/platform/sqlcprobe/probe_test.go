package sqlcprobe

import (
	"context"
	"path/filepath"
	"testing"

	"bajet/internal/platform/database"
	"bajet/internal/platform/money"
)

// PLAN §11-1: sqlc + SQLite + modernc must keep *_minor as money.Amount and
// round-trip it without a float.
func TestMoneyAmountRoundTrip(t *testing.T) {
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "probe.db"), true)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	queries := New(db.DB)
	ctx := context.Background()
	amount := money.MustFromUnits(1_043_912)

	if err := queries.UpsertAssignment(ctx, UpsertAssignmentParams{
		Month:       "2026-01",
		CategoryID:  12,
		AmountMinor: amount,
		UpdatedAt:   "2026-01-02T03:04:05Z",
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	row, err := queries.GetAssignment(ctx, GetAssignmentParams{Month: "2026-01", CategoryID: 12})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if row.AmountMinor != amount {
		t.Fatalf("amount=%d, want %d", row.AmountMinor, amount)
	}

	rows, err := queries.ListAssignments(ctx, ListAssignmentsParams{RowLimit: 10, RowOffset: 0})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(rows) != 1 || rows[0].AmountMinor.String() != "1043912.00" {
		t.Fatalf("rows=%+v", rows)
	}
}
