-- name: ListDeviceTokens :many
SELECT id, public_id, user_id, name, platform, scopes, created_at, last_used_at, revoked_at
FROM device_tokens
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at DESC;

-- name: CreateDeviceToken :one
INSERT INTO device_tokens (public_id, user_id, name, platform, token_hash, scopes, created_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(user_id),
    sqlc.arg(name),
    sqlc.arg(platform),
    sqlc.arg(token_hash),
    sqlc.arg(scopes),
    sqlc.arg(created_at)
)
RETURNING id, public_id, user_id, name, platform, scopes, created_at, last_used_at, revoked_at;

-- name: RevokeDeviceToken :execrows
UPDATE device_tokens
SET revoked_at = sqlc.arg(revoked_at)
WHERE user_id = sqlc.arg(user_id)
  AND public_id = sqlc.arg(public_id)
  AND revoked_at IS NULL;

-- name: FindDeviceTokenByHash :one
SELECT t.id, t.user_id, t.public_id, t.scopes, t.revoked_at,
       u.public_id AS user_public_id, u.username, u.display_name, u.is_admin
FROM device_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = sqlc.arg(token_hash)
  AND u.is_active = 1;

-- name: TouchDeviceToken :exec
UPDATE device_tokens SET last_used_at = sqlc.arg(last_used_at) WHERE id = sqlc.arg(id);
