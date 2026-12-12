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
WHERE (u.public_id = sqlc.arg(user_ref) OR lower(u.username) = lower(sqlc.arg(user_ref)))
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

-- name: MonthGroups :many
SELECT id, public_id, name, sort_order, is_hidden
FROM category_groups
WHERE budget_id = sqlc.arg(budget_id)
ORDER BY sort_order, id;

-- name: MonthCategories :many
SELECT id, public_id, group_id, name, sort_order, is_hidden
FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND is_deleted = 0
ORDER BY sort_order, id;

-- name: MonthAccounts :many
SELECT id, public_id, name, kind, is_on_budget, opening_balance_minor,
       payment_category_id
FROM accounts
WHERE budget_id = sqlc.arg(budget_id)
ORDER BY sort_order, name;

-- name: MonthAssignments :many
SELECT a.month, a.category_id, a.amount_minor
FROM budget_assignments a
JOIN categories c ON c.id = a.category_id
WHERE a.budget_id = sqlc.arg(budget_id)
  AND a.month <= sqlc.arg(month)
  AND c.is_deleted = 0;

-- name: MonthTargets :many
SELECT t.id, t.category_id, t.cadence, t.behavior, t.amount_minor,
       t.due_day, t.due_month, t.due_date, t.repeat_months, t.start_month,
       t.end_month, t.created_at, t.updated_at
FROM category_targets t
JOIN categories c ON c.id = t.category_id
WHERE c.budget_id = sqlc.arg(budget_id)
  AND c.is_deleted = 0
  AND t.end_month IS NULL
ORDER BY t.category_id;

-- name: MonthSnoozes :many
SELECT s.category_id, s.month, s.created_at
FROM target_snoozes s
JOIN categories c ON c.id = s.category_id
WHERE c.budget_id = sqlc.arg(budget_id)
  AND s.month <= sqlc.arg(month);

-- name: MonthTransactions :many
SELECT t.id, t.account_id, t.category_id, t.occurred_on, t.amount_minor,
       t.transfer_group_id
FROM transactions t
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.parent_id IS NULL
  AND t.deleted_at IS NULL
  AND substr(t.occurred_on, 1, 7) <= sqlc.arg(month);

-- name: MonthSplits :many
SELECT s.transaction_id, s.category_id, s.amount_minor
FROM transaction_splits s
JOIN transactions t ON t.id = s.transaction_id
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.parent_id IS NULL
  AND t.deleted_at IS NULL
  AND substr(t.occurred_on, 1, 7) <= sqlc.arg(month);

-- name: MonthsWithData :many
SELECT a.month FROM budget_assignments a
WHERE a.budget_id = sqlc.arg(budget_id)
UNION
SELECT substr(t.occurred_on, 1, 7) AS month FROM transactions t
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.parent_id IS NULL
  AND t.deleted_at IS NULL
ORDER BY 1;

-- name: AssignmentAmount :one
SELECT amount_minor FROM budget_assignments
WHERE budget_id = sqlc.arg(budget_id)
  AND month = sqlc.arg(month)
  AND category_id = sqlc.arg(category_id);

-- name: UpsertAssignment :exec
INSERT INTO budget_assignments (budget_id, month, category_id, amount_minor, updated_at)
VALUES (
    sqlc.arg(budget_id), sqlc.arg(month), sqlc.arg(category_id),
    sqlc.arg(amount_minor), sqlc.arg(updated_at)
)
ON CONFLICT (budget_id, month, category_id) DO UPDATE SET
    amount_minor = excluded.amount_minor,
    updated_at = excluded.updated_at;

-- name: DeleteAssignment :exec
DELETE FROM budget_assignments
WHERE budget_id = sqlc.arg(budget_id)
  AND month = sqlc.arg(month)
  AND category_id = sqlc.arg(category_id);

-- name: CategoryRef :one
SELECT id, public_id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;

-- name: ListTargets :many
SELECT t.id, t.category_id, c.public_id AS category_public_id, t.cadence, t.behavior,
       t.amount_minor, t.due_day, t.due_month, t.due_date, t.repeat_months,
       t.start_month, t.end_month, t.created_at, t.updated_at
FROM category_targets t
JOIN categories c ON c.id = t.category_id
WHERE c.budget_id = sqlc.arg(budget_id)
  AND c.is_deleted = 0
  AND t.end_month IS NULL
ORDER BY t.category_id;

-- name: DeleteActiveTarget :exec
DELETE FROM category_targets
WHERE category_id = sqlc.arg(category_id)
  AND end_month IS NULL;

-- name: CreateTarget :exec
INSERT INTO category_targets (category_id, cadence, behavior, amount_minor,
                              due_day, due_month, due_date, repeat_months,
                              start_month, end_month, created_at, updated_at)
VALUES (
    sqlc.arg(category_id), sqlc.arg(cadence), sqlc.arg(behavior),
    sqlc.arg(amount_minor), sqlc.narg(due_day), sqlc.narg(due_month),
    sqlc.narg(due_date), sqlc.narg(repeat_months), sqlc.narg(start_month),
    sqlc.narg(end_month), sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: DeleteTargets :exec
DELETE FROM category_targets WHERE category_id = sqlc.arg(category_id);

-- name: InsertSnooze :exec
INSERT INTO target_snoozes (category_id, month, created_at)
VALUES (sqlc.arg(category_id), sqlc.arg(month), sqlc.arg(created_at))
ON CONFLICT (category_id, month) DO NOTHING;

-- name: DeleteSnooze :exec
DELETE FROM target_snoozes
WHERE category_id = sqlc.arg(category_id)
  AND month = sqlc.arg(month);
