-- name: ListReminders :many
SELECT r.id, r.public_id, r.budget_id, r.title, r.notes, r.due_on,
       r.recurrence, r.repeat_every, r.lead_days, r.amount_minor,
       r.category_id, c.public_id AS category_public_id, c.name AS category_name,
       r.is_active, r.last_done_on, r.completed_at, r.created_at, r.updated_at
FROM reminders r
LEFT JOIN categories c ON c.id = r.category_id
WHERE r.budget_id = sqlc.arg(budget_id)
ORDER BY r.due_on, r.title;

-- name: GetReminder :one
SELECT r.id, r.public_id, r.budget_id, r.title, r.notes, r.due_on,
       r.recurrence, r.repeat_every, r.lead_days, r.amount_minor,
       r.category_id, c.public_id AS category_public_id, c.name AS category_name,
       r.is_active, r.last_done_on, r.completed_at, r.created_at, r.updated_at
FROM reminders r
LEFT JOIN categories c ON c.id = r.category_id
WHERE r.budget_id = sqlc.arg(budget_id)
  AND r.public_id = sqlc.arg(public_id);

-- name: CreateReminder :one
INSERT INTO reminders (public_id, budget_id, title, notes, due_on, recurrence,
                       repeat_every, lead_days, amount_minor, category_id,
                       is_active, last_done_on, completed_at, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(title), sqlc.arg(notes),
    sqlc.arg(due_on), sqlc.arg(recurrence), sqlc.arg(repeat_every),
    sqlc.arg(lead_days), sqlc.arg(amount_minor), sqlc.narg(category_id),
    sqlc.arg(is_active), NULL, NULL, sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id;

-- name: UpdateReminder :execrows
UPDATE reminders
SET title = sqlc.arg(title), notes = sqlc.arg(notes), due_on = sqlc.arg(due_on),
    recurrence = sqlc.arg(recurrence), repeat_every = sqlc.arg(repeat_every),
    lead_days = sqlc.arg(lead_days), amount_minor = sqlc.arg(amount_minor),
    category_id = sqlc.narg(category_id), is_active = sqlc.arg(is_active),
    last_done_on = sqlc.narg(last_done_on), completed_at = sqlc.narg(completed_at),
    updated_at = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: DeleteReminder :execrows
DELETE FROM reminders
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: CategoryRef :one
SELECT id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;

-- name: BudgetTimezone :one
SELECT timezone FROM budgets
WHERE id = sqlc.arg(budget_id);

-- name: ListCalendarSchedules :many
SELECT s.public_id, s.name, s.amount_minor, s.memo, s.frequency, s.due_on,
       s.last_posted_on, a.public_id AS account_public_id,
       c.public_id AS category_public_id, c.name AS category_name
FROM schedules s
JOIN accounts a ON a.id = s.account_id
LEFT JOIN categories c ON c.id = s.category_id
WHERE s.budget_id = sqlc.arg(budget_id)
  AND s.is_active = 1
ORDER BY s.due_on, s.name;
