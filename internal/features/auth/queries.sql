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

-- name: FindOAuthUser :one
SELECT u.id, u.public_id, u.username, u.display_name, u.locale,
       u.password_hash, u.is_admin, u.is_active, u.deleted_at
FROM auth_identities i
JOIN users u ON u.id = i.user_id
WHERE i.provider = sqlc.arg(provider)
  AND i.subject = sqlc.arg(subject)
LIMIT 1;

-- name: UsernameTaken :one
SELECT EXISTS (
    SELECT 1 FROM users
    WHERE lower(username) = lower(sqlc.arg(username))
      AND deleted_at IS NULL
) AS taken;

-- name: CreateAuthUser :one
INSERT INTO users (public_id, username, display_name, password_hash, locale,
                   is_admin, is_active, created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(username),
    sqlc.arg(display_name),
    sqlc.arg(password_hash),
    sqlc.arg(locale),
    0,
    1,
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id, public_id, username, display_name, locale, password_hash,
          is_admin, is_active, deleted_at;

-- name: CreateAuthIdentity :exec
INSERT INTO auth_identities (user_id, provider, subject, email, created_at, updated_at)
VALUES (
    sqlc.arg(user_id), sqlc.arg(provider), sqlc.arg(subject),
    sqlc.arg(email), sqlc.arg(created_at), sqlc.arg(updated_at)
);
