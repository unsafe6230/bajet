package accounts

import (
	"context"
	"time"

	"bajet/internal/platform/money"
)

type Repository interface {
	List(ctx context.Context, budgetID int64) ([]Account, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Account, error)
	Create(ctx context.Context, account Account, at time.Time) (Account, error)
	Update(ctx context.Context, account Account, at time.Time) error
	Delete(ctx context.Context, budgetID int64, publicID string) error
	BalanceAt(ctx context.Context, accountID int64, on string) (money.Amount, error)
	MarkReconciled(ctx context.Context, accountID int64, on string, at time.Time) error
	FindReconciliation(
		ctx context.Context,
		accountID int64,
		on string,
		balance money.Amount,
	) (Reconciliation, bool, error)
	CreateReconciliation(
		ctx context.Context,
		budgetID, accountID int64,
		on string,
		balance money.Amount,
		at time.Time,
	) (Reconciliation, error)
	SetAdjustment(ctx context.Context, reconciliationID int64, transactionPublicID string) error
	AdjustmentCategory(ctx context.Context, budgetID int64, at time.Time) (int64, error)
	EnsurePaymentCategory(
		ctx context.Context,
		budgetID, accountID int64,
		name string,
		at time.Time,
	) (int64, error)
	CreateAdjustment(
		ctx context.Context,
		budgetID, accountID, categoryID, userID int64,
		on string,
		amount money.Amount,
		at time.Time,
	) (string, error)
}
