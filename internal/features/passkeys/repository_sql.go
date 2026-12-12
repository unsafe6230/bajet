package passkeys

import (
	"context"
	"database/sql"
	"errors"
	"time"

	passkeyssqlc "bajet/internal/features/passkeys/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	queries *passkeyssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: passkeyssqlc.New(db)}
}

func (r *SQLRepository) FindUser(ctx context.Context, publicID string) (User, error) {
	row, err := r.queries.GetPasskeyUser(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserAbsent
	}
	if err != nil {
		return User{}, err
	}
	return User{PublicID: row.PublicID, Username: row.Username, DisplayName: row.DisplayName}, nil
}

func (r *SQLRepository) List(ctx context.Context, publicID string) ([]Stored, error) {
	rows, err := r.queries.ListPasskeys(ctx, publicID)
	if err != nil {
		return nil, err
	}
	result := make([]Stored, 0, len(rows))
	for _, row := range rows {
		result = append(result, Stored{
			CredentialID: row.CredentialID,
			Name:         row.Name,
			Credential:   []byte(row.CredentialJson),
			CreatedAt:    sqltime.Parse(row.CreatedAt),
			LastUsedAt:   sqltime.ParseOptional(row.LastUsedAt),
		})
	}
	return result, nil
}

func (r *SQLRepository) Save(ctx context.Context, publicID string, credential Stored) error {
	affected, err := r.queries.SavePasskey(ctx, passkeyssqlc.SavePasskeyParams{
		CredentialID:   credential.CredentialID,
		Name:           credential.Name,
		CredentialJson: string(credential.Credential),
		CreatedAt:      sqltime.Format(credential.CreatedAt),
		PublicID:       publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrConflict
	}
	return nil
}

func (r *SQLRepository) Touch(
	ctx context.Context,
	publicID string,
	credentialID []byte,
	at time.Time,
) error {
	affected, err := r.queries.TouchPasskey(ctx, passkeyssqlc.TouchPasskeyParams{
		LastUsedAt:   sqltime.Optional(&at),
		CredentialID: credentialID,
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

func (r *SQLRepository) Delete(
	ctx context.Context,
	publicID string,
	credentialID []byte,
) error {
	affected, err := r.queries.DeletePasskey(ctx, passkeyssqlc.DeletePasskeyParams{
		CredentialID: credentialID,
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

func (r *SQLRepository) FindLoginUser(
	ctx context.Context,
	credentialID []byte,
) (User, error) {
	row, err := r.queries.FindPasskeyLoginUser(ctx, credentialID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserAbsent
	}
	if err != nil {
		return User{}, err
	}
	return User{PublicID: row.PublicID, Username: row.Username, DisplayName: row.DisplayName}, nil
}
