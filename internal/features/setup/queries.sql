-- name: CountSetupUsers :one
SELECT COUNT(*) AS total FROM users;

-- name: SetupInsertUser :one
INSERT INTO users (public_id, username, display_name, password_hash, locale,
                   is_admin, is_active, created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(username),
    sqlc.arg(display_name),
    sqlc.arg(password_hash),
    sqlc.arg(locale),
    1,
    1,
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id;

-- name: SetupInsertBudget :one
INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by,
                     created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(name),
    sqlc.arg(currency),
    sqlc.arg(timezone),
    sqlc.arg(first_month),
    sqlc.arg(created_by),
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id;

-- name: SetupInsertMember :exec
INSERT INTO budget_members (budget_id, user_id, role, created_at)
VALUES (sqlc.arg(budget_id), sqlc.arg(user_id), 'owner', sqlc.arg(created_at));
