package schedules

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context, budgetID int64) ([]Schedule, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Schedule, error)
	Create(ctx context.Context, schedule Schedule, at time.Time) (Schedule, error)
	Update(ctx context.Context, schedule Schedule, at time.Time) error
	Delete(ctx context.Context, budgetID int64, publicID string) error
	AccountID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	PayeeID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	CategoryID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	Post(ctx context.Context, schedule Schedule, occurredOn string, at time.Time) (string, error)
}
