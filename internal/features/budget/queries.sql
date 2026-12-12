-- name: ListBudgetsForMember :many
SELECT b.id, b.public_id, b.name, b.currency, b.timezone, b.first_month,
       m.role, b.created_at, b.updated_at
FROM budgets b
JOIN budget_members m ON m.budget_id = b.id
WHERE m.user_id = sqlc.arg(user_id)
ORDER BY b.created_at, b.id;

-- name: GetMembership :one
SELECT b.id, b.public_id, m.role
FROM budgets b
JOIN budget_members m ON m.budget_id = b.id
WHERE b.public_id = sqlc.arg(budget_public_id)
  AND m.user_id = sqlc.arg(user_id)
LIMIT 1;

-- name: GetBudgetByPublicID :one
SELECT id, public_id, name, currency, timezone, first_month, created_at, updated_at
FROM budgets
WHERE public_id = sqlc.arg(public_id);

-- name: CreateBudget :one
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
RETURNING id, public_id, name, currency, timezone, first_month, created_at, updated_at;

-- name: UpdateBudget :execrows
UPDATE budgets
SET name       = sqlc.arg(name),
    timezone   = sqlc.arg(timezone),
    updated_at = sqlc.arg(updated_at)
WHERE public_id = sqlc.arg(public_id);

-- name: AddBudgetMember :execrows
INSERT INTO budget_members (budget_id, user_id, role, created_at)
SELECT sqlc.arg(budget_id), u.id, sqlc.arg(role), sqlc.arg(created_at)
FROM users u
WHERE u.public_id = sqlc.arg(user_public_id)
  AND u.deleted_at IS NULL
  AND u.is_active = 1
ON CONFLICT (budget_id, user_id) DO UPDATE SET role = excluded.role;

-- name: RemoveBudgetMember :execrows
DELETE FROM budget_members
WHERE budget_id = sqlc.arg(budget_id)
  AND user_id = (SELECT id FROM users WHERE public_id = sqlc.arg(user_public_id));

-- name: ListBudgetMembers :many
SELECT u.public_id, u.username, u.display_name, m.role, m.created_at
FROM budget_members m
JOIN users u ON u.id = m.user_id
WHERE m.budget_id = sqlc.arg(budget_id)
ORDER BY m.created_at, u.username;

-- name: AddBudgetMemberByUserID :exec
INSERT INTO budget_members (budget_id, user_id, role, created_at)
VALUES (sqlc.arg(budget_id), sqlc.arg(user_id), sqlc.arg(role), sqlc.arg(created_at))
ON CONFLICT (budget_id, user_id) DO UPDATE SET role = excluded.role;

-- name: CountBudgetOwners :one
SELECT COUNT(*) AS total FROM budget_members
WHERE budget_id = sqlc.arg(budget_id) AND role = 'owner';
