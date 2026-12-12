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
			PublicID:   row.PublicID,
			UserID:     row.UserID,
			Name:       row.Name,
			Platform:   row.Platform,
			Scopes:     splitScopes(row.Scopes),
			CreatedAt:  parseTime(row.CreatedAt),
			LastUsedAt: parseOptionalTime(row.LastUsedAt),
			RevokedAt:  parseOptionalTime(row.RevokedAt),
		})
	}
	return tokens, nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	token DeviceToken,
	hash string,
) (DeviceToken, error) {
	row, err := r.queries.CreateDeviceToken(ctx, apitokensqlc.CreateDeviceTokenParams{
		PublicID:  token.PublicID,
		UserID:    token.UserID,
		Name:      token.Name,
		Platform:  token.Platform,
		TokenHash: hash,
		Scopes:    strings.Join(token.Scopes, ","),
		CreatedAt: formatTime(token.CreatedAt),
	})
	if err != nil {
		return DeviceToken{}, err
	}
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
		ID:          row.ID,
		UserID:      row.UserID,
		PublicID:    row.PublicID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		IsAdmin:     row.IsAdmin == 1,
		Scopes:      splitScopes(row.Scopes),
		RevokedAt:   parseOptionalTime(row.RevokedAt),
	}, nil
}

func (r *SQLRepository) Touch(ctx context.Context, id int64, at time.Time) error {
	return r.queries.TouchDeviceToken(ctx, apitokensqlc.TouchDeviceTokenParams{
		LastUsedAt: sql.NullString{String: formatTime(at), Valid: true},
		ID:         id,
	})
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
