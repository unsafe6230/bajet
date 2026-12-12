package transactions

import (
	"context"
	"errors"
	"testing"
	"time"

	"bajet/internal/platform/money"
)

type fixture struct {
	service  *Service
	repo     *MemoryRepository
	checking int64
	savings  int64
	food     int64
	fun      int64
}

func newFixture() fixture {
	repo := NewMemoryRepository()
	checking := repo.AddAccount("acc_checking", money.MustFromUnits(1000))
	savings := repo.AddAccount("acc_savings", money.MustFromUnits(0))
	food := repo.AddCategory("cat_food")
	fun := repo.AddCategory("cat_fun")
	repo.AddPayee("pay_market")
	now := func() time.Time { return time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC) }
	return fixture{
		service: NewService(repo, now), repo: repo,
		checking: checking, savings: savings, food: food, fun: fun,
	}
}

func TestCreateRejectsZeroAndThreeDecimals(t *testing.T) {
	fx := newFixture()
	ctx := context.Background()
	for _, amount := range []string{"0", "0.00", "1.234"} {
		_, err := fx.service.Create(ctx, 1, 1, CreateRequest{
			AccountPublicID: "acc_checking", OccurredOn: "2026-08-02",
			Amount: amount, CategoryPublicID: "cat_food",
		})
		if err == nil {
			t.Fatalf("amount %q accepted", amount)
		}
	}
}

func TestSplitMismatchByOneCent(t *testing.T) {
	fx := newFixture()
	ctx := context.Background()
	_, err := fx.service.Create(ctx, 1, 1, CreateRequest{
		AccountPublicID: "acc_checking", OccurredOn: "2026-08-02", Amount: "-10.00",
		Splits: []SplitRequest{
			{CategoryPublicID: "cat_food", Amount: "-5.00"},
			{CategoryPublicID: "cat_fun", Amount: "-4.99"},
		},
	})
	if !errors.Is(err, ErrSplitMismatch) {
		t.Fatalf("got %v", err)
	}
}

func TestSplitKeepsParentSumAndBalance(t *testing.T) {
	fx := newFixture()
	ctx := context.Background()
	created, err := fx.service.Create(ctx, 1, 1, CreateRequest{
		AccountPublicID: "acc_checking", OccurredOn: "2026-08-02", Amount: "-10.00",
		Splits: []SplitRequest{
			{CategoryPublicID: "cat_food", Amount: "-6.00"},
			{CategoryPublicID: "cat_fun", Amount: "-4.00"},
		},
	})
	if err != nil {
		t.Fatalf("create split: %v", err)
	}
	if len(created.Splits) != 2 || created.Amount != money.MustFromUnits(-10) {
		t.Fatalf("split=%+v", created)
	}
	want := money.MustFromUnits(990)
	if got := fx.repo.Balance(fx.checking); got != want {
		t.Fatalf("balance=%s want %s", got, want)
	}
	updated, err := fx.service.Update(ctx, 1, created.PublicID, UpdateRequest{
		Splits: &[]SplitRequest{
			{CategoryPublicID: "cat_food", Amount: "-2.50"},
			{CategoryPublicID: "cat_fun", Amount: "-7.50"},
		},
	})
	if err != nil {
		t.Fatalf("update split: %v", err)
	}
	if len(updated.Splits) != 2 || updated.Splits[0].Amount != money.FromMinor(-250) {
		t.Fatalf("updated=%+v", updated)
	}
}

func TestTransferMovesMoneyAndDeleteRemovesBothRows(t *testing.T) {
	fx := newFixture()
	ctx := context.Background()
	rows, err := fx.service.Transfer(ctx, 1, 1, TransferRequest{
		FromAccountPublicID: "acc_checking", ToAccountPublicID: "acc_savings",
		Amount: "250.00", OccurredOn: "2026-08-03",
	})
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if len(rows) != 2 || fx.repo.Balance(fx.checking) != money.MustFromUnits(750) ||
		fx.repo.Balance(fx.savings) != money.MustFromUnits(250) {
		t.Fatalf("after transfer rows=%d checking=%s savings=%s", len(rows),
			fx.repo.Balance(fx.checking), fx.repo.Balance(fx.savings))
	}
	if err := fx.service.Delete(ctx, 1, rows[0].PublicID); err != nil {
		t.Fatalf("delete transfer: %v", err)
	}
	if got := fx.repo.Balance(fx.checking); got != money.MustFromUnits(1000) {
		t.Fatalf("checking after delete=%s", got)
	}
	if got := fx.repo.Balance(fx.savings); got != 0 {
		t.Fatalf("savings after delete=%s", got)
	}
}

func TestTransferToSameAccountIsRejected(t *testing.T) {
	fx := newFixture()
	_, err := fx.service.Transfer(context.Background(), 1, 1, TransferRequest{
		FromAccountPublicID: "acc_checking", ToAccountPublicID: "acc_checking",
		Amount: "1.00", OccurredOn: "2026-08-03",
	})
	if !errors.Is(err, ErrSameAccount) {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateAmountKeepsLedgerBalanced(t *testing.T) {
	fx := newFixture()
	ctx := context.Background()
	created, _ := fx.service.Create(ctx, 1, 1, CreateRequest{
		AccountPublicID: "acc_checking", OccurredOn: "2026-08-02",
		Amount: "-50.00", CategoryPublicID: "cat_food",
	})
	amount := "-75.00"
	if _, err := fx.service.Update(ctx, 1, created.PublicID, UpdateRequest{
		Amount: &amount,
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got := fx.repo.Balance(fx.checking); got != money.MustFromUnits(925) {
		t.Fatalf("balance=%s", got)
	}
}
