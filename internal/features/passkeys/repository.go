package passkeys

import (
	"context"
	"time"
)

type Repository interface {
	FindUser(ctx context.Context, publicID string) (User, error)
	List(ctx context.Context, publicID string) ([]Stored, error)
	Save(ctx context.Context, publicID string, credential Stored) error
	Touch(ctx context.Context, publicID string, credentialID []byte, at time.Time) error
	Delete(ctx context.Context, publicID string, credentialID []byte) error
	FindLoginUser(ctx context.Context, credentialID []byte) (User, error)
}

// Stored is one row of auth_passkeys with its encoded credential.
type Stored struct {
	CredentialID []byte
	Name         string
	Credential   []byte
	CreatedAt    time.Time
	LastUsedAt   *time.Time
}
