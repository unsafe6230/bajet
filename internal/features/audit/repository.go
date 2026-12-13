package audit

import (
	"context"
	"time"
)

type Repository interface {
	Insert(ctx context.Context, event Event, detail string) error
	List(ctx context.Context, budgetID int64, action string, limit, offset int) ([]Event, error)
	Count(ctx context.Context, budgetID int64, action string) (int64, error)
	DefaultBudget(ctx context.Context, userID int64) (int64, error)
}

type BudgetLookup interface {
	DefaultScopeID(ctx context.Context, userID int64) (int64, error)
}

type ListQuery struct {
	Page    int
	PerPage int
	Action  string
	At      time.Time
}
