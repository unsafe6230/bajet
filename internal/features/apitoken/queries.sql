-- name: ListDeviceTokens :many
SELECT id, public_id, user_id, name, label, platform, scopes, created_at,
       last_used_at, last_ip, revoked_at, rotated_from_id
FROM device_tokens
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at DESC, id DESC;

-- name: GetDeviceToken :one
SELECT id, public_id, user_id, name, label, platform, scopes, created_at,
       last_used_at, last_ip, revoked_at, rotated_from_id
FROM device_tokens
WHERE user_id = sqlc.arg(user_id)
  AND public_id = sqlc.arg(public_id);

-- name: CreateDeviceToken :one
INSERT INTO device_tokens (public_id, user_id, name, label, platform, token_hash,
                           scopes, created_at, rotated_from_id)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(user_id),
    sqlc.arg(name),
    sqlc.arg(label),
    sqlc.arg(platform),
    sqlc.arg(token_hash),
    sqlc.arg(scopes),
    sqlc.arg(created_at),
    sqlc.narg(rotated_from_id)
)
RETURNING id, public_id, user_id, name, label, platform, scopes, created_at,
          last_used_at, last_ip, revoked_at, rotated_from_id;

-- name: RevokeDeviceToken :execrows
UPDATE device_tokens
SET revoked_at = sqlc.arg(revoked_at)
WHERE user_id = sqlc.arg(user_id)
  AND public_id = sqlc.arg(public_id)
  AND revoked_at IS NULL;

-- name: FindDeviceTokenByHash :one
SELECT t.id, t.user_id, t.public_id AS device_public_id, t.scopes,
       t.last_used_at, t.revoked_at,
       u.public_id AS user_public_id, u.username, u.display_name, u.is_admin
FROM device_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = sqlc.arg(token_hash)
  AND u.is_active = 1;

-- name: TouchDeviceToken :execrows
UPDATE device_tokens
SET last_used_at = sqlc.arg(last_used_at),
    last_ip      = sqlc.arg(last_ip)
WHERE id = sqlc.arg(id)
  AND (last_used_at IS NULL OR last_used_at < sqlc.arg(threshold));

-- name: DeleteActivePairings :execrows
DELETE FROM device_pairings
WHERE user_id = sqlc.arg(user_id)
  AND platform = sqlc.arg(platform)
  AND consumed_at IS NULL;

-- name: CreateDevicePairing :one
INSERT INTO device_pairings (public_id, code_hash, user_id, budget_id, platform,
                             label, scopes, expires_at, created_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(code_hash),
    sqlc.arg(user_id),
    sqlc.arg(budget_id),
    sqlc.arg(platform),
    sqlc.arg(label),
    sqlc.arg(scopes),
    sqlc.arg(expires_at),
    sqlc.arg(created_at)
)
RETURNING id, public_id, user_id, budget_id, platform, label, scopes,
          expires_at, consumed_at, attempts, created_at;

-- name: ListDevicePairings :many
SELECT id, public_id, user_id, budget_id, platform, label, scopes,
       expires_at, consumed_at, attempts, created_at
FROM device_pairings
WHERE user_id = sqlc.arg(user_id)
  AND consumed_at IS NULL
  AND expires_at > sqlc.arg(at)
ORDER BY created_at DESC, id DESC;

-- name: FindDevicePairingByHash :one
SELECT id, public_id, user_id, budget_id, platform, label, scopes,
       expires_at, consumed_at, attempts, created_at
FROM device_pairings
WHERE code_hash = sqlc.arg(code_hash)
ORDER BY id DESC
LIMIT 1;

-- name: MarkDevicePairingConsumed :execrows
UPDATE device_pairings
SET consumed_at = sqlc.arg(consumed_at)
WHERE id = sqlc.arg(id)
  AND consumed_at IS NULL;

-- name: BumpDevicePairingAttempts :exec
UPDATE device_pairings SET attempts = attempts + 1 WHERE id = sqlc.arg(id);

-- name: DeleteDevicePairing :execrows
DELETE FROM device_pairings
WHERE user_id = sqlc.arg(user_id)
  AND public_id = sqlc.arg(public_id);

-- name: DevicePairingIdentity :one
SELECT u.public_id AS user_public_id, u.username, u.display_name,
       b.public_id AS budget_public_id, b.name AS budget_name
FROM users u
JOIN budgets b ON b.id = sqlc.arg(budget_id)
WHERE u.id = sqlc.arg(user_id);
