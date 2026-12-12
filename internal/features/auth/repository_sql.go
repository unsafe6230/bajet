package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	authsqlc "bajet/internal/features/auth/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	queries *authsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: authsqlc.New(db)}
}

func (r *SQLRepository) FindForLogin(ctx context.Context, username string) (LoginUser, error) {
	row, err := r.queries.FindUserForLogin(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return LoginUser{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginUser{}, err
	}
	return LoginUser{
		ID:           row.ID,
		PublicID:     row.PublicID,
		Username:     row.Username,
		DisplayName:  row.DisplayName,
		Locale:       row.Locale,
		PasswordHash: row.PasswordHash,
		IsAdmin:      row.IsAdmin == 1,
		IsActive:     row.IsActive == 1,
		Deleted:      row.DeletedAt.Valid,
	}, nil
}

func (r *SQLRepository) TouchLastLogin(ctx context.Context, id int64, at time.Time) error {
	return r.queries.TouchUserLastLogin(ctx, authsqlc.TouchUserLastLoginParams{
		LastLoginAt: sqltime.Optional(&at),
		UpdatedAt:   sqltime.Format(at),
		ID:          id,
	})
}
