package budget

import (
	"context"
	"database/sql"
	"errors"
	"time"

	budgetsqlc "bajet/internal/features/budget/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *budgetsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: budgetsqlc.New(db)}
}

func (r *SQLRepository) ListForMember(ctx context.Context, userID int64) ([]Budget, error) {
	rows, err := r.queries.ListBudgetsForMember(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]Budget, 0, len(rows))
	for _, row := range rows {
		result = append(result, Budget{
			ID:         row.ID,
			PublicID:   row.PublicID,
			Name:       row.Name,
			Currency:   row.Currency,
			Timezone:   row.Timezone,
			FirstMonth: row.FirstMonth,
			Role:       row.Role,
		})
	}
	return result, nil
}

func (r *SQLRepository) Membership(
	ctx context.Context,
	budgetPublicID string,
	userID int64,
) (Membership, error) {
	row, err := r.queries.GetMembership(ctx, budgetsqlc.GetMembershipParams{
		BudgetPublicID: budgetPublicID,
		UserID:         userID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Membership{}, ErrNotFound
	}
	if err != nil {
		return Membership{}, err
	}
	return Membership{ID: row.ID, PublicID: row.PublicID, Role: row.Role}, nil
}

func (r *SQLRepository) Get(ctx context.Context, publicID string) (Budget, error) {
	row, err := r.queries.GetBudgetByPublicID(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return Budget{}, ErrNotFound
	}
	if err != nil {
		return Budget{}, err
	}
	return Budget{
		ID:         row.ID,
		PublicID:   row.PublicID,
		Name:       row.Name,
		Currency:   row.Currency,
		Timezone:   row.Timezone,
		FirstMonth: row.FirstMonth,
	}, nil
}

// Create inserts the budget and its owner membership in one transaction.
func (r *SQLRepository) Create(
	ctx context.Context,
	budget Budget,
	ownerUserID int64,
	at time.Time,
) (Budget, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Budget{}, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := r.queries.WithTx(tx)
	row, err := queries.CreateBudget(ctx, budgetsqlc.CreateBudgetParams{
		PublicID:   budget.PublicID,
		Name:       budget.Name,
		Currency:   budget.Currency,
		Timezone:   budget.Timezone,
		FirstMonth: budget.FirstMonth,
		CreatedBy:  ownerUserID,
		CreatedAt:  sqltime.Format(at),
		UpdatedAt:  sqltime.Format(at),
	})
	if err != nil {
		return Budget{}, err
	}
	if err := queries.AddBudgetMemberByUserID(ctx, budgetsqlc.AddBudgetMemberByUserIDParams{
		BudgetID:  row.ID,
		UserID:    ownerUserID,
		Role:      roleOwner,
		CreatedAt: sqltime.Format(at),
	}); err != nil {
		return Budget{}, err
	}
	if err := tx.Commit(); err != nil {
		return Budget{}, err
	}
	budget.ID = row.ID
	budget.Role = roleOwner
	return budget, nil
}

func (r *SQLRepository) Update(
	ctx context.Context,
	publicID, name, timezone string,
	at time.Time,
) error {
	affected, err := r.queries.UpdateBudget(ctx, budgetsqlc.UpdateBudgetParams{
		Name:      name,
		Timezone:  timezone,
		UpdatedAt: sqltime.Format(at),
		PublicID:  publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) AddMember(
	ctx context.Context,
	budgetID int64,
	userPublicID, role string,
	at time.Time,
) error {
	affected, err := r.queries.AddBudgetMember(ctx, budgetsqlc.AddBudgetMemberParams{
		BudgetID:     budgetID,
		Role:         role,
		CreatedAt:    sqltime.Format(at),
		UserPublicID: userPublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrMemberTaken
	}
	return nil
}

func (r *SQLRepository) RemoveMember(
	ctx context.Context,
	budgetID int64,
	userPublicID string,
) error {
	affected, err := r.queries.RemoveBudgetMember(ctx, budgetsqlc.RemoveBudgetMemberParams{
		BudgetID:     budgetID,
		UserPublicID: userPublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrMemberTaken
	}
	return nil
}

func (r *SQLRepository) ListMembers(ctx context.Context, budgetID int64) ([]Member, error) {
	rows, err := r.queries.ListBudgetMembers(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Member, 0, len(rows))
	for _, row := range rows {
		result = append(result, Member{
			UserPublicID: row.PublicID,
			Username:     row.Username,
			DisplayName:  row.DisplayName,
			Role:         row.Role,
		})
	}
	return result, nil
}

func (r *SQLRepository) OwnerCount(ctx context.Context, budgetID int64) (int64, error) {
	return r.queries.CountBudgetOwners(ctx, budgetID)
}
