-- name: ListCategoryGroups :many
SELECT g.id, g.public_id, g.budget_id, g.name, g.sort_order, g.is_hidden,
       g.created_at, g.updated_at,
       EXISTS (
           SELECT 1 FROM categories c
           JOIN accounts a ON a.payment_category_id = c.id
           WHERE c.group_id = g.id
       ) AS is_locked
FROM category_groups g
WHERE g.budget_id = sqlc.arg(budget_id)
ORDER BY g.sort_order, g.name;

-- name: GetCategoryGroup :one
SELECT g.id, g.public_id, g.budget_id, g.name, g.sort_order, g.is_hidden,
       g.created_at, g.updated_at,
       EXISTS (
           SELECT 1 FROM categories c
           JOIN accounts a ON a.payment_category_id = c.id
           WHERE c.group_id = g.id
       ) AS is_locked
FROM category_groups g
WHERE g.budget_id = sqlc.arg(budget_id)
  AND g.public_id = sqlc.arg(public_id);

-- name: CreateCategoryGroup :one
INSERT INTO category_groups (public_id, budget_id, name, sort_order, is_hidden,
                             created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(name), sqlc.arg(sort_order),
    sqlc.arg(is_hidden), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id, budget_id, name, sort_order, is_hidden, created_at, updated_at;

-- name: UpdateCategoryGroup :execrows
UPDATE category_groups
SET name = sqlc.arg(name), sort_order = sqlc.arg(sort_order),
    is_hidden = sqlc.arg(is_hidden), updated_at = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: DeleteCategoryGroup :execrows
DELETE FROM category_groups
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: ListCategories :many
SELECT c.id, c.public_id, c.budget_id, c.group_id, g.public_id AS group_public_id,
       g.name AS group_name, c.name, c.sort_order, c.is_hidden, c.is_deleted,
       c.created_at, c.updated_at
FROM categories c
JOIN category_groups g ON g.id = c.group_id
WHERE c.budget_id = sqlc.arg(budget_id)
  AND c.is_deleted = 0
ORDER BY g.sort_order, g.name, c.sort_order, c.name;

-- name: GetCategory :one
SELECT c.id, c.public_id, c.budget_id, c.group_id, g.public_id AS group_public_id,
       g.name AS group_name, c.name, c.sort_order, c.is_hidden, c.is_deleted,
       c.created_at, c.updated_at
FROM categories c
JOIN category_groups g ON g.id = c.group_id
WHERE c.budget_id = sqlc.arg(budget_id)
  AND c.public_id = sqlc.arg(public_id);

-- name: CreateCategory :one
INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, is_hidden,
                        is_deleted, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id),
    (SELECT id FROM category_groups WHERE category_groups.budget_id = sqlc.arg(budget_id)
        AND category_groups.public_id = sqlc.arg(group_public_id)),
    sqlc.arg(name), sqlc.arg(sort_order), sqlc.arg(is_hidden), 0,
    sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING categories.id, categories.public_id, categories.budget_id, categories.group_id,
          categories.name, categories.sort_order, categories.is_hidden,
          categories.is_deleted, categories.created_at, categories.updated_at;

-- name: UpdateCategory :execrows
UPDATE categories
SET group_id = (SELECT id FROM category_groups WHERE category_groups.budget_id = sqlc.arg(budget_id)
        AND category_groups.public_id = sqlc.arg(group_public_id)),
    name = sqlc.arg(name),
    sort_order = sqlc.arg(sort_order),
    is_hidden = sqlc.arg(is_hidden),
    updated_at = sqlc.arg(updated_at)
WHERE categories.budget_id = sqlc.arg(budget_id)
  AND categories.public_id = sqlc.arg(public_id)
  AND categories.is_deleted = 0;

-- name: SoftDeleteCategory :execrows
UPDATE categories
SET is_deleted = 1, updated_at = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;

-- name: HardDeleteCategory :execrows
DELETE FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;

-- name: CategoryUsage :one
SELECT
    (SELECT COUNT(*) FROM transactions WHERE transactions.category_id = sqlc.arg(category_id))
  + (SELECT COUNT(*) FROM transaction_splits WHERE transaction_splits.category_id = sqlc.arg(category_id))
  + (SELECT COUNT(*) FROM schedules WHERE schedules.category_id = sqlc.arg(category_id))
    AS total;
