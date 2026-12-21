package users

import (
	"context"
	"database/sql"
	"errors"
	"time"

	userssqlc "bajet/internal/features/users/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	queries *userssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: userssqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]User, 0, len(rows))
	for _, row := range rows {
		result = append(result, User{
			ID:          row.ID,
			PublicID:    row.PublicID,
			Username:    row.Username,
			DisplayName: row.DisplayName,
			Locale:      row.Locale,
			IsAdmin:     row.IsAdmin == 1,
			IsActive:    row.IsActive == 1,
			LastLoginAt: sqltime.ParseOptional(row.LastLoginAt),
			CreatedAt:   sqltime.Parse(row.CreatedAt),
			UpdatedAt:   sqltime.Parse(row.UpdatedAt),
		})
	}
	return result, nil
}

func (r *SQLRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}

func (r *SQLRepository) FindByPublicID(ctx context.Context, publicID string) (User, error) {
	row, err := r.queries.GetUserByPublicID(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return User{
		ID:          row.ID,
		PublicID:    row.PublicID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		Locale:      row.Locale,
		IsAdmin:     row.IsAdmin == 1,
		IsActive:    row.IsActive == 1,
		LastLoginAt: sqltime.ParseOptional(row.LastLoginAt),
		CreatedAt:   sqltime.Parse(row.CreatedAt),
		UpdatedAt:   sqltime.Parse(row.UpdatedAt),
	}, nil
}

func (r *SQLRepository) FindByUsername(ctx context.Context, username string) (Credentials, error) {
	row, err := r.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return Credentials{}, ErrNotFound
	}
	if err != nil {
		return Credentials{}, err
	}
	return Credentials{
		User: User{
			ID:          row.ID,
			PublicID:    row.PublicID,
			Username:    row.Username,
			DisplayName: row.DisplayName,
			Locale:      row.Locale,
			IsAdmin:     row.IsAdmin == 1,
			IsActive:    row.IsActive == 1,
			LastLoginAt: sqltime.ParseOptional(row.LastLoginAt),
			CreatedAt:   sqltime.Parse(row.CreatedAt),
			UpdatedAt:   sqltime.Parse(row.UpdatedAt),
		},
		PasswordHash: row.PasswordHash,
	}, nil
}

func (r *SQLRepository) Create(ctx context.Context, user User, passwordHash string) (User, error) {
	row, err := r.queries.CreateUser(ctx, userssqlc.CreateUserParams{
		PublicID:     user.PublicID,
		Username:     user.Username,
		DisplayName:  user.DisplayName,
		PasswordHash: passwordHash,
		Locale:       user.Locale,
		IsAdmin:      boolInt(user.IsAdmin),
		IsActive:     boolInt(user.IsActive),
		CreatedAt:    sqltime.Format(user.CreatedAt),
		UpdatedAt:    sqltime.Format(user.UpdatedAt),
	})
	if err != nil {
		return User{}, err
	}
	user.ID = row.ID
	return user, nil
}

func (r *SQLRepository) UpdateProfile(
	ctx context.Context,
	publicID, displayName, locale string,
	at time.Time,
) error {
	affected, err := r.queries.UpdateUserProfile(ctx, userssqlc.UpdateUserProfileParams{
		DisplayName: displayName,
		Locale:      locale,
		UpdatedAt:   sqltime.Format(at),
		PublicID:    publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) UpdatePassword(
	ctx context.Context,
	publicID, passwordHash string,
	at time.Time,
) error {
	affected, err := r.queries.UpdateUserPassword(ctx, userssqlc.UpdateUserPasswordParams{
		PasswordHash: passwordHash,
		UpdatedAt:    sqltime.Format(at),
		PublicID:     publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) SetActive(
	ctx context.Context,
	publicID string,
	active bool,
	at time.Time,
) error {
	affected, err := r.queries.SetUserActive(ctx, userssqlc.SetUserActiveParams{
		IsActive:  boolInt(active),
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

func (r *SQLRepository) SetAdmin(
	ctx context.Context,
	publicID string,
	isAdmin bool,
	at time.Time,
) error {
	affected, err := r.queries.SetUserAdmin(ctx, userssqlc.SetUserAdminParams{
		IsAdmin:   boolInt(isAdmin),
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

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
