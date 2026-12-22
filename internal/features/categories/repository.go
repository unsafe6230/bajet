package categories

import (
	"context"
	"time"
)

type Repository interface {
	ListGroups(ctx context.Context, budgetID int64) ([]Group, error)
	GetGroup(ctx context.Context, budgetID int64, publicID string) (Group, error)
	CreateGroup(ctx context.Context, group Group, at time.Time) (Group, error)
	UpdateGroup(ctx context.Context, group Group, at time.Time) error
	ReorderGroups(ctx context.Context, budgetID int64, groups []Group, at time.Time) error
	DeleteGroup(ctx context.Context, budgetID int64, publicID string) error
	List(ctx context.Context, budgetID int64) ([]Category, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Category, error)
	Create(ctx context.Context, category Category, at time.Time) (Category, error)
	Update(ctx context.Context, category Category, at time.Time) error
	ReorderCategories(
		ctx context.Context,
		budgetID int64,
		categories []Category,
		at time.Time,
	) error
	Delete(ctx context.Context, budgetID int64, publicID string, at time.Time) error
}
