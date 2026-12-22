-- name: GetSiteSettings :one
SELECT public_registration
FROM site_settings
WHERE id = 1;

-- name: UpsertSiteSettings :exec
INSERT INTO site_settings (id, public_registration, updated_at)
VALUES (1, sqlc.arg(public_registration), sqlc.arg(updated_at))
ON CONFLICT (id) DO UPDATE SET
    public_registration = excluded.public_registration,
    updated_at          = excluded.updated_at;

-- name: ListOAuthProviders :many
SELECT provider, enabled, client_id, client_secret, issuer_url, scopes,
       apple_team_id, apple_key_id, apple_private_key
FROM auth_providers
ORDER BY provider;

-- name: UpsertOAuthProvider :exec
INSERT INTO auth_providers (
    provider, enabled, client_id, client_secret, issuer_url, scopes,
    apple_team_id, apple_key_id, apple_private_key, created_at, updated_at
)
VALUES (
    sqlc.arg(provider), sqlc.arg(enabled), sqlc.arg(client_id),
    sqlc.arg(client_secret), sqlc.arg(issuer_url), sqlc.arg(scopes),
    sqlc.arg(apple_team_id), sqlc.arg(apple_key_id), sqlc.arg(apple_private_key),
    sqlc.arg(created_at), sqlc.arg(updated_at)
)
ON CONFLICT (provider) DO UPDATE SET
    enabled           = excluded.enabled,
    client_id         = excluded.client_id,
    client_secret     = excluded.client_secret,
    issuer_url        = excluded.issuer_url,
    scopes            = excluded.scopes,
    apple_team_id     = excluded.apple_team_id,
    apple_key_id      = excluded.apple_key_id,
    apple_private_key = excluded.apple_private_key,
    updated_at        = excluded.updated_at;
