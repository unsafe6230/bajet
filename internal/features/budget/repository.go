package budget

import (
	"context"
	"time"

	"bajet/internal/platform/money"
)

type CategoryRef struct {
	ID       int64
	PublicID string
}

type CategoryTarget struct {
	CategoryID   int64
	PublicID     string
	Cadence      string
	Behavior     string
	Amount       money.Amount
	DueDay       *int
	DueMonth     *int
	DueDate      *string
	RepeatMonths *int
	StartMonth   *string
	EndMonth     *string
}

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

	MonthInput(ctx context.Context, budgetID int64, firstMonth, month string) (MonthInput, error)
	Months(ctx context.Context, budgetID int64) ([]string, error)
	UpsertAssignments(
		ctx context.Context,
		budgetID int64,
		month string,
		items []assignmentInput,
		at time.Time,
	) error
	MoveAssignment(
		ctx context.Context,
		budgetID int64,
		month string,
		fromCategoryID, toCategoryID int64,
		amount money.Amount,
		at time.Time,
	) error
	CategoryRef(ctx context.Context, budgetID int64, publicID string) (CategoryRef, error)
	ListTargets(ctx context.Context, budgetID int64) ([]CategoryTarget, error)
	UpsertTarget(
		ctx context.Context,
		budgetID int64,
		categoryID int64,
		target CategoryTarget,
		at time.Time,
	) error
	DeleteTarget(ctx context.Context, budgetID int64, categoryID int64) error
	SnoozeTarget(
		ctx context.Context,
		budgetID int64,
		month string,
		categoryID int64,
		at time.Time,
	) error
	UnsnoozeTarget(ctx context.Context, budgetID int64, month string, categoryID int64) error
}
