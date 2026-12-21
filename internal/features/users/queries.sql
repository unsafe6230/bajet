-- name: ListUsers :many
SELECT id, public_id, username, display_name, locale, is_admin, is_active,
       last_login_at, created_at, updated_at
FROM users
WHERE deleted_at IS NULL
ORDER BY username;

-- name: CountUsers :one
SELECT COUNT(*) AS total FROM users;

-- name: GetUserByPublicID :one
SELECT id, public_id, username, display_name, locale, is_admin, is_active,
       last_login_at, created_at, updated_at
FROM users
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: GetUserByUsername :one
SELECT id, public_id, username, display_name, password_hash, locale, is_admin,
       is_active, last_login_at, created_at, updated_at
FROM users
WHERE lower(username) = lower(sqlc.arg(username))
  AND deleted_at IS NULL;

-- name: CreateUser :one
INSERT INTO users (public_id, username, display_name, password_hash, locale,
                   is_admin, is_active, created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(username),
    sqlc.arg(display_name),
    sqlc.arg(password_hash),
    sqlc.arg(locale),
    sqlc.arg(is_admin),
    sqlc.arg(is_active),
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id, public_id, username, display_name, locale, is_admin, is_active,
          last_login_at, created_at, updated_at;

-- name: UpdateUserProfile :execrows
UPDATE users
SET display_name = sqlc.arg(display_name),
    locale       = sqlc.arg(locale),
    updated_at   = sqlc.arg(updated_at)
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: UpdateUserPassword :execrows
UPDATE users
SET password_hash = sqlc.arg(password_hash),
    updated_at    = sqlc.arg(updated_at)
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: SetUserActive :execrows
UPDATE users
SET is_active  = sqlc.arg(is_active),
    updated_at = sqlc.arg(updated_at)
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: SetUserAdmin :execrows
UPDATE users
SET is_admin  = sqlc.arg(is_admin),
    updated_at = sqlc.arg(updated_at)
WHERE public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;
