-- name: ListSchedules :many
SELECT s.id, s.public_id, s.budget_id, s.account_id, a.public_id AS account_public_id,
       s.payee_id, p.public_id AS payee_public_id,
       s.category_id, c.public_id AS category_public_id,
       s.name, s.amount_minor, s.memo, s.frequency, s.due_on, s.is_active,
       s.last_posted_on, s.posted_month, s.created_at, s.updated_at
FROM schedules s
JOIN accounts a ON a.id = s.account_id
LEFT JOIN payees p ON p.id = s.payee_id
LEFT JOIN categories c ON c.id = s.category_id
WHERE s.budget_id = sqlc.arg(budget_id)
ORDER BY s.due_on, s.name;

-- name: GetSchedule :one
SELECT s.id, s.public_id, s.budget_id, s.account_id, a.public_id AS account_public_id,
       s.payee_id, p.public_id AS payee_public_id,
       s.category_id, c.public_id AS category_public_id,
       s.name, s.amount_minor, s.memo, s.frequency, s.due_on, s.is_active,
       s.last_posted_on, s.posted_month, s.created_at, s.updated_at
FROM schedules s
JOIN accounts a ON a.id = s.account_id
LEFT JOIN payees p ON p.id = s.payee_id
LEFT JOIN categories c ON c.id = s.category_id
WHERE s.budget_id = sqlc.arg(budget_id)
  AND s.public_id = sqlc.arg(public_id);

-- name: CreateSchedule :one
INSERT INTO schedules (public_id, budget_id, account_id, payee_id, category_id, name,
                       amount_minor, memo, frequency, due_on, is_active,
                       last_posted_on, posted_month, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(account_id),
    sqlc.narg(payee_id), sqlc.narg(category_id), sqlc.arg(name),
    sqlc.arg(amount_minor), sqlc.arg(memo), sqlc.arg(frequency), sqlc.arg(due_on),
    sqlc.arg(is_active), NULL, NULL, sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id;

-- name: UpdateSchedule :execrows
UPDATE schedules
SET account_id = sqlc.arg(account_id), payee_id = sqlc.narg(payee_id),
    category_id = sqlc.narg(category_id), name = sqlc.arg(name),
    amount_minor = sqlc.arg(amount_minor), memo = sqlc.arg(memo),
    frequency = sqlc.arg(frequency), due_on = sqlc.arg(due_on),
    is_active = sqlc.arg(is_active), updated_at = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: DeleteSchedule :execrows
DELETE FROM schedules
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: AccountRef :one
SELECT id FROM accounts
WHERE budget_id = sqlc.arg(budget_id) AND public_id = sqlc.arg(public_id);

-- name: PayeeRef :one
SELECT id FROM payees
WHERE budget_id = sqlc.arg(budget_id) AND public_id = sqlc.arg(public_id);

-- name: CategoryRef :one
SELECT id FROM categories
WHERE budget_id = sqlc.arg(budget_id) AND public_id = sqlc.arg(public_id) AND is_deleted = 0;

-- name: CreateScheduledTransaction :one
INSERT INTO transactions (public_id, budget_id, account_id, payee_id, category_id,
                          occurred_on, amount_minor, memo, state, source,
                          created_by, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(account_id),
    sqlc.narg(payee_id), sqlc.narg(category_id), sqlc.arg(occurred_on),
    sqlc.arg(amount_minor), sqlc.arg(memo), 'uncleared', 'scheduled',
    sqlc.narg(created_by), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id, occurred_on, amount_minor;

-- name: MarkSchedulePosted :execrows
UPDATE schedules
SET last_posted_on = sqlc.arg(last_posted_on), posted_month = sqlc.arg(posted_month),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);
