package apitoken

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context, userID int64) ([]DeviceToken, error)
	Get(ctx context.Context, userID int64, publicID string) (DeviceToken, error)
	Create(ctx context.Context, token DeviceToken, hash string) (DeviceToken, error)
	Revoke(ctx context.Context, userID int64, publicID string, at time.Time) error
	FindByHash(ctx context.Context, hash string) (Found, error)
	Touch(ctx context.Context, id int64, at time.Time, ip string, threshold time.Time) error

	CreatePairing(ctx context.Context, pairing Pairing, codeHash string) (Pairing, error)
	ListPairings(ctx context.Context, userID int64, at time.Time) ([]Pairing, error)
	FindPairingByHash(ctx context.Context, hash string) (Pairing, error)
	MarkPairingConsumed(ctx context.Context, id int64, at time.Time) (bool, error)
	BumpPairingAttempts(ctx context.Context, id int64) error
	DeletePairing(ctx context.Context, userID int64, publicID string) error
	DeleteActivePairings(ctx context.Context, userID int64, platform string) error
	PairingIdentity(ctx context.Context, userID, budgetID int64) (Identity, error)
}

// Found is the row needed to authenticate a bearer token. PublicID is the
// user's public id; DevicePublicID is the token's own handle.
type Found struct {
	ID             int64
	UserID         int64
	PublicID       string
	DevicePublicID string
	Username       string
	DisplayName    string
	IsAdmin        bool
	Scopes         []string
	LastUsedAt     *time.Time
	RevokedAt      *time.Time
}
