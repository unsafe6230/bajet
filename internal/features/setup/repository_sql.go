package setup

import (
	"context"
	"database/sql"
	"fmt"

	setupsqlc "bajet/internal/features/setup/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *setupsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: setupsqlc.New(db)}
}

func (r *SQLRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.queries.CountSetupUsers(ctx)
}

// Initialize is one transaction: user, budget, and owner membership appear
// together or not at all. The user count is read inside it, so two racing setup
// requests cannot both succeed.
func (r *SQLRepository) Initialize(ctx context.Context, input Input) (Initialized, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Initialized{}, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := r.queries.WithTx(tx)
	total, err := queries.CountSetupUsers(ctx)
	if err != nil {
		return Initialized{}, err
	}
	if total > 0 {
		return Initialized{}, ErrAlreadyInitialized
	}
	at := sqltime.Format(input.At)
	userID, err := queries.SetupInsertUser(ctx, setupsqlc.SetupInsertUserParams{
		PublicID:     input.UserPublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		PasswordHash: input.PasswordHash,
		Locale:       input.Locale,
		CreatedAt:    at,
		UpdatedAt:    at,
	})
	if err != nil {
		return Initialized{}, fmt.Errorf("insert setup user: %w", err)
	}
	budgetID, err := queries.SetupInsertBudget(ctx, setupsqlc.SetupInsertBudgetParams{
		PublicID:   input.BudgetPublicID,
		Name:       input.BudgetName,
		Currency:   input.Currency,
		Timezone:   input.Timezone,
		FirstMonth: input.FirstMonth,
		CreatedBy:  userID,
		CreatedAt:  at,
		UpdatedAt:  at,
	})
	if err != nil {
		return Initialized{}, fmt.Errorf("insert setup budget: %w", err)
	}
	if err := queries.SetupInsertMember(ctx, setupsqlc.SetupInsertMemberParams{
		BudgetID:  budgetID,
		UserID:    userID,
		CreatedAt: at,
	}); err != nil {
		return Initialized{}, fmt.Errorf("insert setup membership: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Initialized{}, err
	}
	return Initialized{
		UserID:       userID,
		UserPublicID: input.UserPublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		Locale:       input.Locale,
		BudgetID:     budgetID,
		BudgetPublic: input.BudgetPublicID,
		BudgetName:   input.BudgetName,
		Currency:     input.Currency,
		Timezone:     input.Timezone,
		FirstMonth:   input.FirstMonth,
	}, nil
}
