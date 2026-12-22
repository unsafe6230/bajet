package sitesettings

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sitesettingssqlc "bajet/internal/features/sitesettings/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *sitesettingssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: sitesettingssqlc.New(db)}
}

func (r *SQLRepository) Get(ctx context.Context) (Settings, error) {
	registration, err := r.queries.GetSiteSettings(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Settings{}, err
	}
	rows, err := r.queries.ListOAuthProviders(ctx)
	if err != nil {
		return Settings{}, err
	}
	providers := make([]OAuthProvider, 0, len(rows))
	for _, row := range rows {
		providers = append(providers, OAuthProvider{
			Provider:        row.Provider,
			Enabled:         row.Enabled == 1,
			ClientID:        row.ClientID,
			ClientSecret:    row.ClientSecret,
			IssuerURL:       row.IssuerUrl,
			Scopes:          row.Scopes,
			AppleTeamID:     row.AppleTeamID,
			AppleKeyID:      row.AppleKeyID,
			ApplePrivateKey: row.ApplePrivateKey,
		})
	}
	return Settings{
		PublicRegistration: registration == 1,
		Providers:          providers,
	}, nil
}

func (r *SQLRepository) Save(ctx context.Context, settings Settings, at time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	stamp := sqltime.Format(at)
	if err := queries.UpsertSiteSettings(ctx, sitesettingssqlc.UpsertSiteSettingsParams{
		PublicRegistration: boolInt(settings.PublicRegistration),
		UpdatedAt:          stamp,
	}); err != nil {
		return err
	}
	for _, provider := range settings.Providers {
		if err := queries.UpsertOAuthProvider(ctx, providerParams(provider, stamp)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func providerParams(
	provider OAuthProvider,
	stamp string,
) sitesettingssqlc.UpsertOAuthProviderParams {
	return sitesettingssqlc.UpsertOAuthProviderParams{
		Provider:        provider.Provider,
		Enabled:         boolInt(provider.Enabled),
		ClientID:        provider.ClientID,
		ClientSecret:    provider.ClientSecret,
		IssuerUrl:       provider.IssuerURL,
		Scopes:          provider.Scopes,
		AppleTeamID:     provider.AppleTeamID,
		AppleKeyID:      provider.AppleKeyID,
		ApplePrivateKey: provider.ApplePrivateKey,
		CreatedAt:       stamp,
		UpdatedAt:       stamp,
	}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
