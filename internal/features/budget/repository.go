package budget

import (
	"context"
	"time"
)

type Repository interface {
	ListForMember(ctx context.Context, userID int64) ([]Budget, error)
	Membership(ctx context.Context, budgetPublicID string, userID int64) (Membership, error)
	Get(ctx context.Context, publicID string) (Budget, error)
	Create(ctx context.Context, budget Budget, ownerUserID int64, at time.Time) (Budget, error)
	Update(ctx context.Context, publicID, name, timezone string, at time.Time) error
	AddMember(ctx context.Context, budgetID int64, userPublicID, role string, at time.Time) error
	RemoveMember(ctx context.Context, budgetID int64, userPublicID string) error
	ListMembers(ctx context.Context, budgetID int64) ([]Member, error)
	OwnerCount(ctx context.Context, budgetID int64) (int64, error)
}
