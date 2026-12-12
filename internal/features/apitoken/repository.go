package apitoken

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context, userID int64) ([]DeviceToken, error)
	Create(ctx context.Context, token DeviceToken, hash string) (DeviceToken, error)
	Revoke(ctx context.Context, userID int64, publicID string, at time.Time) error
	FindByHash(ctx context.Context, hash string) (Found, error)
	Touch(ctx context.Context, id int64, at time.Time) error
}

// Found is the row needed to authenticate a bearer token.
type Found struct {
	ID          int64
	UserID      int64
	PublicID    string
	Username    string
	DisplayName string
	IsAdmin     bool
	Scopes      []string
	RevokedAt   *time.Time
}
