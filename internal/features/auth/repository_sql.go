package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	authsqlc "bajet/internal/features/auth/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *authsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: authsqlc.New(db)}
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

func (r *SQLRepository) UsernameTaken(ctx context.Context, username string) (bool, error) {
	return r.queries.UsernameTaken(ctx, username)
}

func (r *SQLRepository) CreateUser(
	ctx context.Context,
	input CreateUserInput,
) (LoginUser, error) {
	row, err := r.queries.CreateAuthUser(ctx, authsqlc.CreateAuthUserParams{
		PublicID:     input.PublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		PasswordHash: input.PasswordHash,
		Locale:       input.Locale,
		CreatedAt:    sqltime.Format(input.At),
		UpdatedAt:    sqltime.Format(input.At),
	})
	if err != nil {
		return LoginUser{}, mapCreateUserError(err)
	}
	return loginUserFromCreateRow(row), nil
}

func (r *SQLRepository) FindOAuthUser(
	ctx context.Context,
	provider, subject string,
) (LoginUser, error) {
	row, err := r.queries.FindOAuthUser(ctx, authsqlc.FindOAuthUserParams{
		Provider: provider,
		Subject:  subject,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return LoginUser{}, ErrOAuthIdentityNotFound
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

func (r *SQLRepository) CreateOAuthUser(
	ctx context.Context,
	input OAuthUserInput,
) (LoginUser, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return LoginUser{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	row, err := queries.CreateAuthUser(ctx, authsqlc.CreateAuthUserParams{
		PublicID:     input.PublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		PasswordHash: "",
		Locale:       input.Locale,
		CreatedAt:    sqltime.Format(input.At),
		UpdatedAt:    sqltime.Format(input.At),
	})
	if err != nil {
		return LoginUser{}, mapCreateUserError(err)
	}
	if err := queries.CreateAuthIdentity(ctx, authsqlc.CreateAuthIdentityParams{
		UserID:    row.ID,
		Provider:  input.Provider,
		Subject:   input.Subject,
		Email:     input.Email,
		CreatedAt: sqltime.Format(input.At),
		UpdatedAt: sqltime.Format(input.At),
	}); err != nil {
		return LoginUser{}, err
	}
	if err := tx.Commit(); err != nil {
		return LoginUser{}, err
	}
	return loginUserFromCreateRow(row), nil
}

func loginUserFromCreateRow(row authsqlc.CreateAuthUserRow) LoginUser {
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
	}
}

func mapCreateUserError(err error) error {
	if strings.Contains(strings.ToLower(err.Error()), "unique") {
		return ErrUsernameTaken
	}
	return err
}
