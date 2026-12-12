-- name: GetAssignment :one
SELECT month, category_id, amount_minor, updated_at
FROM budget_assignments
WHERE month = sqlc.arg(month) AND category_id = sqlc.arg(category_id);

-- name: UpsertAssignment :exec
INSERT INTO budget_assignments (month, category_id, amount_minor, updated_at)
VALUES (sqlc.arg(month), sqlc.arg(category_id), sqlc.arg(amount_minor), sqlc.arg(updated_at))
ON CONFLICT (month, category_id) DO UPDATE
SET amount_minor = excluded.amount_minor, updated_at = excluded.updated_at;

-- name: ListAssignments :many
SELECT month, category_id, amount_minor, updated_at
FROM budget_assignments
ORDER BY month, category_id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
