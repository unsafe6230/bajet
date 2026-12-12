-- name: GetPasskeyUser :one
SELECT id, public_id, username, display_name
FROM users
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL
  AND is_active = 1;

-- name: ListPasskeys :many
SELECT p.credential_id, p.name, p.credential_json, p.created_at, p.last_used_at
FROM auth_passkeys p
JOIN users u ON u.id = p.user_id
WHERE u.public_id = sqlc.arg(public_id)
  AND u.deleted_at IS NULL
  AND u.is_active = 1
ORDER BY p.created_at, p.id;

-- name: SavePasskey :execrows
INSERT INTO auth_passkeys (user_id, credential_id, name, credential_json, created_at)
SELECT u.id,
       sqlc.arg(credential_id),
       sqlc.arg(name),
       sqlc.arg(credential_json),
       sqlc.arg(created_at)
FROM users u
WHERE u.public_id = sqlc.arg(public_id)
  AND u.deleted_at IS NULL
  AND u.is_active = 1
ON CONFLICT (credential_id) DO NOTHING;

-- name: TouchPasskey :execrows
UPDATE auth_passkeys
SET last_used_at = sqlc.arg(last_used_at)
WHERE credential_id = sqlc.arg(credential_id)
  AND user_id = (SELECT id FROM users
                 WHERE public_id = sqlc.arg(public_id)
                   AND deleted_at IS NULL
                   AND is_active = 1);

-- name: DeletePasskey :execrows
DELETE FROM auth_passkeys
WHERE credential_id = sqlc.arg(credential_id)
  AND user_id = (SELECT id FROM users
                 WHERE public_id = sqlc.arg(public_id)
                   AND deleted_at IS NULL
                   AND is_active = 1);

-- name: FindPasskeyLoginUser :one
SELECT u.public_id, u.username, u.display_name
FROM auth_passkeys p
JOIN users u ON u.id = p.user_id
WHERE p.credential_id = sqlc.arg(credential_id)
  AND u.deleted_at IS NULL
  AND u.is_active = 1
LIMIT 1;
