package payees

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context, budgetID int64) ([]Payee, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Payee, error)
	FindByName(ctx context.Context, budgetID int64, name string) (Payee, error)
	Create(ctx context.Context, payee Payee, at time.Time) (Payee, error)
	Update(ctx context.Context, payee Payee, at time.Time) error
	Delete(ctx context.Context, budgetID int64, publicID string) error
	CategoryID(ctx context.Context, budgetID int64, publicID string) (int64, error)
}
