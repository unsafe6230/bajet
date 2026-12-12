-- name: ListPayees :many
SELECT p.id, p.public_id, p.budget_id, p.name, p.last_category_id,
       c.public_id AS last_category_public_id, p.ignored, p.created_at, p.updated_at
FROM payees p
LEFT JOIN categories c ON c.id = p.last_category_id
WHERE p.budget_id = sqlc.arg(budget_id)
ORDER BY lower(p.name);

-- name: GetPayee :one
SELECT p.id, p.public_id, p.budget_id, p.name, p.last_category_id,
       c.public_id AS last_category_public_id, p.ignored, p.created_at, p.updated_at
FROM payees p
LEFT JOIN categories c ON c.id = p.last_category_id
WHERE p.budget_id = sqlc.arg(budget_id)
  AND p.public_id = sqlc.arg(public_id);

-- name: FindPayeeByName :one
SELECT id, public_id, budget_id, name, last_category_id, ignored, created_at, updated_at
FROM payees
WHERE budget_id = sqlc.arg(budget_id)
  AND lower(name) = lower(sqlc.arg(name));

-- name: CreatePayee :one
INSERT INTO payees (public_id, budget_id, name, last_category_id, ignored, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(name), sqlc.narg(last_category_id),
    sqlc.arg(ignored), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id, budget_id, name, last_category_id, ignored, created_at, updated_at;

-- name: UpdatePayee :execrows
UPDATE payees
SET name = sqlc.arg(name), last_category_id = sqlc.narg(last_category_id),
    ignored = sqlc.arg(ignored), updated_at = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: DeletePayee :execrows
DELETE FROM payees
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: CategoryRef :one
SELECT id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;
