package transactions

import (
	"context"
	"time"

	"bajet/internal/platform/money"
)

type AccountRef struct {
	ID       int64
	PublicID string
	Kind     string
}

type Repository interface {
	List(ctx context.Context, budgetID int64, query ListQuery) ([]Transaction, int64, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Transaction, error)
	Create(ctx context.Context, input NewTransaction, at time.Time) (Transaction, error)
	Update(
		ctx context.Context,
		budgetID int64,
		input UpdateInput,
		at time.Time,
	) (Transaction, error)
	Delete(ctx context.Context, budgetID int64, publicID string, at time.Time) error
	TransferCreate(ctx context.Context, input TransferInput, at time.Time) ([]Transaction, error)
	TransferRows(ctx context.Context, budgetID int64, groupID string) ([]Transaction, error)
	TransferUpdate(
		ctx context.Context,
		budgetID int64,
		groupID, occurredOn, memo, state string,
		magnitude money.Amount,
		at time.Time,
	) error
	TransferDelete(ctx context.Context, budgetID int64, groupID string, at time.Time) error
	Account(ctx context.Context, budgetID int64, publicID string) (AccountRef, error)
	PayeeID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	CategoryID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	SetPayeeLastCategory(
		ctx context.Context,
		budgetID, payeeID, categoryID int64,
		at time.Time,
	) error
}
