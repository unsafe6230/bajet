package auth

import (
	"context"
	"time"
)

// LoginUser is the row login needs and nothing more.
type LoginUser struct {
	ID           int64
	PublicID     string
	Username     string
	DisplayName  string
	Locale       string
	PasswordHash string
	IsAdmin      bool
	IsActive     bool
	Deleted      bool
}

type Repository interface {
	FindForLogin(ctx context.Context, username string) (LoginUser, error)
	TouchLastLogin(ctx context.Context, id int64, at time.Time) error
	UsernameTaken(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, input CreateUserInput) (LoginUser, error)
	FindOAuthUser(ctx context.Context, provider, subject string) (LoginUser, error)
	CreateOAuthUser(ctx context.Context, input OAuthUserInput) (LoginUser, error)
}
