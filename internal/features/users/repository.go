package users

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context) ([]User, error)
	Count(ctx context.Context) (int64, error)
	FindByPublicID(ctx context.Context, publicID string) (User, error)
	FindByUsername(ctx context.Context, username string) (Credentials, error)
	Create(ctx context.Context, user User, passwordHash string) (User, error)
	UpdateProfile(ctx context.Context, publicID, displayName, locale string, at time.Time) error
	UpdatePassword(ctx context.Context, publicID, passwordHash string, at time.Time) error
	SetActive(ctx context.Context, publicID string, active bool, at time.Time) error
	SetAdmin(ctx context.Context, publicID string, isAdmin bool, at time.Time) error
}
