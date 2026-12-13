package apitoken

import (
	"context"
	"database/sql"
	"strings"
	"time"

	apitokensqlc "bajet/internal/features/apitoken/sqlc"
)

type SQLRepository struct {
	queries *apitokensqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: apitokensqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context, userID int64) ([]DeviceToken, error) {
	rows, err := r.queries.ListDeviceTokens(ctx, userID)
	if err != nil {
		return nil, err
	}
	tokens := make([]DeviceToken, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, DeviceToken{
			ID: row.ID, PublicID: row.PublicID, UserID: row.UserID, Name: row.Name,
			Label: row.Label, Platform: row.Platform, Scopes: splitScopes(row.Scopes),
			CreatedAt:     parseTime(row.CreatedAt),
			LastUsedAt:    parseOptionalTime(row.LastUsedAt),
			LastIP:        row.LastIp.String,
			RevokedAt:     parseOptionalTime(row.RevokedAt),
			RotatedFromID: nullableID(row.RotatedFromID),
		})
	}
	return tokens, nil
}

func (r *SQLRepository) Get(
	ctx context.Context,
	userID int64,
	publicID string,
) (DeviceToken, error) {
	row, err := r.queries.GetDeviceToken(ctx, apitokensqlc.GetDeviceTokenParams{
		UserID: userID, PublicID: publicID,
	})
	if err == sql.ErrNoRows {
		return DeviceToken{}, ErrNotFound
	}
	if err != nil {
		return DeviceToken{}, err
	}
	return DeviceToken{
		ID: row.ID, PublicID: row.PublicID, UserID: row.UserID, Name: row.Name,
		Label: row.Label, Platform: row.Platform, Scopes: splitScopes(row.Scopes),
		CreatedAt:     parseTime(row.CreatedAt),
		LastUsedAt:    parseOptionalTime(row.LastUsedAt),
		LastIP:        row.LastIp.String,
		RevokedAt:     parseOptionalTime(row.RevokedAt),
		RotatedFromID: nullableID(row.RotatedFromID),
	}, nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	token DeviceToken,
	hash string,
) (DeviceToken, error) {
	row, err := r.queries.CreateDeviceToken(ctx, apitokensqlc.CreateDeviceTokenParams{
		PublicID:      token.PublicID,
		UserID:        token.UserID,
		Name:          token.Name,
		Label:         token.Label,
		Platform:      token.Platform,
		TokenHash:     hash,
		Scopes:        strings.Join(token.Scopes, ","),
		CreatedAt:     formatTime(token.CreatedAt),
		RotatedFromID: nullableParam(token.RotatedFromID),
	})
	if err != nil {
		return DeviceToken{}, err
	}
	token.ID = row.ID
	token.CreatedAt = parseTime(row.CreatedAt)
	return token, nil
}

func (r *SQLRepository) Revoke(
	ctx context.Context,
	userID int64,
	publicID string,
	at time.Time,
) error {
	affected, err := r.queries.RevokeDeviceToken(ctx, apitokensqlc.RevokeDeviceTokenParams{
		RevokedAt: sql.NullString{String: formatTime(at), Valid: true},
		UserID:    userID,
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

func (r *SQLRepository) FindByHash(ctx context.Context, hash string) (Found, error) {
	row, err := r.queries.FindDeviceTokenByHash(ctx, hash)
	if err == sql.ErrNoRows {
		return Found{}, ErrNotFound
	}
	if err != nil {
		return Found{}, err
	}
	return Found{
		ID:             row.ID,
		UserID:         row.UserID,
		PublicID:       row.UserPublicID,
		DevicePublicID: row.DevicePublicID,
		Username:       row.Username,
		DisplayName:    row.DisplayName,
		IsAdmin:        row.IsAdmin == 1,
		Scopes:         splitScopes(row.Scopes),
		LastUsedAt:     parseOptionalTime(row.LastUsedAt),
		RevokedAt:      parseOptionalTime(row.RevokedAt),
	}, nil
}

func (r *SQLRepository) Touch(
	ctx context.Context,
	id int64,
	at time.Time,
	ip string,
	threshold time.Time,
) error {
	_, err := r.queries.TouchDeviceToken(ctx, apitokensqlc.TouchDeviceTokenParams{
		LastUsedAt: sql.NullString{String: formatTime(at), Valid: true},
		LastIp:     sql.NullString{String: ip, Valid: ip != ""},
		ID:         id,
		Threshold:  sql.NullString{String: formatTime(threshold), Valid: true},
	})
	return err
}

func (r *SQLRepository) CreatePairing(
	ctx context.Context,
	pairing Pairing,
	codeHash string,
) (Pairing, error) {
	row, err := r.queries.CreateDevicePairing(ctx, apitokensqlc.CreateDevicePairingParams{
		PublicID:  pairing.PublicID,
		CodeHash:  codeHash,
		UserID:    pairing.UserID,
		BudgetID:  pairing.BudgetID,
		Platform:  pairing.Platform,
		Label:     pairing.Label,
		Scopes:    strings.Join(pairing.Scopes, ","),
		ExpiresAt: formatTime(pairing.ExpiresAt),
		CreatedAt: formatTime(pairing.CreatedAt),
	})
	if err != nil {
		return Pairing{}, err
	}
	pairing.ID = row.ID
	pairing.CreatedAt = parseTime(row.CreatedAt)
	return pairing, nil
}

func (r *SQLRepository) ListPairings(
	ctx context.Context,
	userID int64,
	at time.Time,
) ([]Pairing, error) {
	rows, err := r.queries.ListDevicePairings(ctx, apitokensqlc.ListDevicePairingsParams{
		UserID: userID,
		At:     formatTime(at),
	})
	if err != nil {
		return nil, err
	}
	pairings := make([]Pairing, 0, len(rows))
	for _, row := range rows {
		pairings = append(pairings, pairingFromList(row))
	}
	return pairings, nil
}

func (r *SQLRepository) FindPairingByHash(ctx context.Context, hash string) (Pairing, error) {
	row, err := r.queries.FindDevicePairingByHash(ctx, hash)
	if err == sql.ErrNoRows {
		return Pairing{}, ErrNotFound
	}
	if err != nil {
		return Pairing{}, err
	}
	return pairingFromFind(row), nil
}

func (r *SQLRepository) MarkPairingConsumed(
	ctx context.Context,
	id int64,
	at time.Time,
) (bool, error) {
	affected, err := r.queries.MarkDevicePairingConsumed(
		ctx,
		apitokensqlc.MarkDevicePairingConsumedParams{
			ConsumedAt: sql.NullString{String: formatTime(at), Valid: true},
			ID:         id,
		},
	)
	return affected == 1, err
}

func (r *SQLRepository) BumpPairingAttempts(ctx context.Context, id int64) error {
	return r.queries.BumpDevicePairingAttempts(ctx, id)
}

func (r *SQLRepository) DeletePairing(ctx context.Context, userID int64, publicID string) error {
	affected, err := r.queries.DeleteDevicePairing(ctx, apitokensqlc.DeleteDevicePairingParams{
		UserID: userID, PublicID: publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) DeleteActivePairings(
	ctx context.Context,
	userID int64,
	platform string,
) error {
	_, err := r.queries.DeleteActivePairings(ctx, apitokensqlc.DeleteActivePairingsParams{
		UserID: userID, Platform: platform,
	})
	return err
}

func (r *SQLRepository) PairingIdentity(
	ctx context.Context,
	userID, budgetID int64,
) (Identity, error) {
	row, err := r.queries.DevicePairingIdentity(ctx, apitokensqlc.DevicePairingIdentityParams{
		UserID: userID, BudgetID: budgetID,
	})
	if err == sql.ErrNoRows {
		return Identity{}, ErrNotFound
	}
	if err != nil {
		return Identity{}, err
	}
	return Identity{
		UserPublicID:   row.UserPublicID,
		Username:       row.Username,
		DisplayName:    row.DisplayName,
		BudgetPublicID: row.BudgetPublicID,
		BudgetName:     row.BudgetName,
	}, nil
}

func pairingFromList(row apitokensqlc.ListDevicePairingsRow) Pairing {
	return pairingFrom(
		row.ID, row.PublicID, row.UserID, row.BudgetID, row.Platform, row.Label,
		row.Scopes, row.ExpiresAt, row.ConsumedAt, row.Attempts, row.CreatedAt,
	)
}

func pairingFromFind(row apitokensqlc.FindDevicePairingByHashRow) Pairing {
	return pairingFrom(
		row.ID, row.PublicID, row.UserID, row.BudgetID, row.Platform, row.Label,
		row.Scopes, row.ExpiresAt, row.ConsumedAt, row.Attempts, row.CreatedAt,
	)
}

func pairingFrom(
	id int64,
	publicID string,
	userID, budgetID int64,
	platform, label, scopes, expiresAt string,
	consumedAt sql.NullString,
	attempts int64,
	createdAt string,
) Pairing {
	return Pairing{
		ID: id, PublicID: publicID, UserID: userID, BudgetID: budgetID,
		Platform: platform, Label: label, Scopes: splitScopes(scopes),
		ExpiresAt: parseTime(expiresAt), ConsumedAt: parseOptionalTime(consumedAt),
		Attempts: int(attempts), CreatedAt: parseTime(createdAt),
	}
}

func splitScopes(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func parseTime(raw string) time.Time {
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func parseOptionalTime(raw sql.NullString) *time.Time {
	if !raw.Valid {
		return nil
	}
	parsed := parseTime(raw.String)
	return &parsed
}

func nullableID(raw sql.NullInt64) *int64 {
	if !raw.Valid {
		return nil
	}
	value := raw.Int64
	return &value
}

func nullableParam(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}
