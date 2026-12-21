package accounts

import (
	"context"
	"errors"
	"testing"
	"time"

	"bajet/internal/platform/money"
)

func newService() (*Service, *MemoryRepository) {
	repo := NewMemoryRepository()
	now := func() time.Time { return time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC) }
	return NewService(repo, now), repo
}

func TestCreateValidatesKindAndClosingNeedsZeroBalance(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	if _, err := service.Create(ctx, 1, 1, CreateRequest{
		Name: "Kas", Kind: "wallet",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid kind: %v", err)
	}
	account, err := service.Create(ctx, 1, 1, CreateRequest{
		Name: "Kas", Kind: "cash", OpeningBalance: "10.00",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	repo.PutTransaction(account.ID, money.MustFromUnits(5), "2026-08-02")
	closed := true
	_, err = service.Update(ctx, 1, account.PublicID, UpdateRequest{IsClosed: &closed})
	if !errors.Is(err, ErrAccountHasBalance) {
		t.Fatalf("close with balance: %v", err)
	}
	repo.PutTransaction(account.ID, money.MustFromUnits(-5), "2026-08-04")
	zero := "0"
	updated, err := service.Update(ctx, 1, account.PublicID, UpdateRequest{
		OpeningBalance: &zero, IsClosed: &closed,
	})
	if err != nil {
		t.Fatalf("close zero balance: %v", err)
	}
	if !updated.IsClosed {
		t.Fatal("account should be closed")
	}
}

func TestCreateAcceptsYnabKindsAndBudgetDefaults(t *testing.T) {
	service, _ := newService()
	ctx := context.Background()
	cases := []struct {
		kind     string
		onBudget bool
	}{
		{"e_wallet", true},
		{"line_of_credit", true},
		{"mortgage", false},
		{"auto_loan", false},
		{"asset", false},
		{"liability", false},
	}
	for _, tc := range cases {
		account, err := service.Create(ctx, 1, 1, CreateRequest{
			Name: tc.kind, Kind: tc.kind, OpeningBalance: "1.00",
		})
		if err != nil {
			t.Fatalf("create %s: %v", tc.kind, err)
		}
		if account.IsOnBudget != tc.onBudget {
			t.Fatalf("%s on budget=%v, want %v", tc.kind, account.IsOnBudget, tc.onBudget)
		}
	}
}

func TestReconcileCreatesAdjustmentAndIsIdempotent(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	account, err := service.Create(ctx, 1, 7, CreateRequest{
		Name: "Tabungan", Kind: "savings", OpeningBalance: "100.00",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	repo.PutTransaction(account.ID, money.MustFromUnits(-20), "2026-08-03")
	request := ReconcileRequest{StatementBalance: "90.00", ReconciledOn: "2026-08-31"}
	first, err := service.Reconcile(ctx, 1, 7, account.PublicID, request)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if first.AdjustmentID == nil {
		t.Fatal("difference must become an adjustment transaction")
	}
	second, err := service.Reconcile(ctx, 1, 7, account.PublicID, request)
	if err != nil {
		t.Fatalf("second reconcile: %v", err)
	}
	if first.PublicID != second.PublicID {
		t.Fatal("same account, date, and balance must be one reconciliation")
	}
}
