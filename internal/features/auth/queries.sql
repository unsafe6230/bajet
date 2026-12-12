-- name: FindUserForLogin :one
SELECT id, public_id, username, display_name, locale, password_hash, is_admin,
       is_active, deleted_at
FROM users
WHERE lower(username) = lower(sqlc.arg(username))
LIMIT 1;

-- name: TouchUserLastLogin :exec
UPDATE users
SET last_login_at = sqlc.arg(last_login_at),
    updated_at    = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);
