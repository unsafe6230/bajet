-- name: ListAccounts :many
SELECT a.id, a.public_id, a.budget_id, a.name, a.kind, a.opening_balance_minor,
       a.is_on_budget, a.is_closed, a.sort_order, a.created_at, a.updated_at,
       a.opening_balance_minor + COALESCE((
           SELECT SUM(t.amount_minor) FROM transactions t
           WHERE t.account_id = a.id AND t.parent_id IS NULL AND t.deleted_at IS NULL
       ), 0) AS balance
FROM accounts a
WHERE a.budget_id = sqlc.arg(budget_id)
ORDER BY a.sort_order, a.name;

-- name: GetAccount :one
SELECT a.id, a.public_id, a.budget_id, a.name, a.kind, a.opening_balance_minor,
       a.is_on_budget, a.is_closed, a.sort_order, a.created_at, a.updated_at,
       a.opening_balance_minor + COALESCE((
           SELECT SUM(t.amount_minor) FROM transactions t
           WHERE t.account_id = a.id AND t.parent_id IS NULL AND t.deleted_at IS NULL
       ), 0) AS balance
FROM accounts a
WHERE a.budget_id = sqlc.arg(budget_id)
  AND a.public_id = sqlc.arg(public_id);

-- name: CreateAccount :one
INSERT INTO accounts (public_id, budget_id, name, kind, opening_balance_minor,
                      is_on_budget, is_closed, sort_order, created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(budget_id),
    sqlc.arg(name),
    sqlc.arg(kind),
    sqlc.arg(opening_balance_minor),
    sqlc.arg(is_on_budget),
    sqlc.arg(is_closed),
    sqlc.arg(sort_order),
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id, public_id, budget_id, name, kind, opening_balance_minor,
          is_on_budget, is_closed, sort_order, created_at, updated_at;

-- name: UpdateAccount :execrows
UPDATE accounts
SET name                  = sqlc.arg(name),
    kind                  = sqlc.arg(kind),
    opening_balance_minor = sqlc.arg(opening_balance_minor),
    is_on_budget          = sqlc.arg(is_on_budget),
    is_closed             = sqlc.arg(is_closed),
    sort_order            = sqlc.arg(sort_order),
    updated_at            = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: DeleteAccount :execrows
DELETE FROM accounts
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: AccountBalance :one
SELECT a.opening_balance_minor + COALESCE(SUM(t.amount_minor), 0) AS balance
FROM accounts a
LEFT JOIN transactions t ON t.account_id = a.id AND t.parent_id IS NULL AND t.deleted_at IS NULL
WHERE a.id = sqlc.arg(account_id)
GROUP BY a.id;

-- name: AccountBalanceAt :one
SELECT a.opening_balance_minor + COALESCE(SUM(t.amount_minor), 0) AS balance
FROM accounts a
LEFT JOIN transactions t ON t.account_id = a.id AND t.parent_id IS NULL AND t.deleted_at IS NULL
    AND t.occurred_on <= sqlc.arg(reconciled_on)
WHERE a.id = sqlc.arg(account_id)
GROUP BY a.id;

-- name: MarkAccountReconciled :exec
UPDATE transactions
SET state = 'reconciled', updated_at = sqlc.arg(updated_at)
WHERE account_id = sqlc.arg(account_id)
  AND occurred_on <= sqlc.arg(reconciled_on)
  AND deleted_at IS NULL
  AND parent_id IS NULL;

-- name: FindReconciliation :one
SELECT r.id, r.public_id, r.budget_id, r.account_id, r.reconciled_on,
       r.statement_balance_minor, r.adjustment_transaction_id,
       t.public_id AS adjustment_public_id, r.created_at
FROM reconciliations r
LEFT JOIN transactions t ON t.id = r.adjustment_transaction_id
WHERE r.account_id = sqlc.arg(account_id)
  AND r.reconciled_on = sqlc.arg(reconciled_on)
  AND r.statement_balance_minor = sqlc.arg(statement_balance_minor);

-- name: CreateReconciliation :one
INSERT INTO reconciliations (public_id, budget_id, account_id, reconciled_on,
                             statement_balance_minor, created_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(budget_id),
    sqlc.arg(account_id),
    sqlc.arg(reconciled_on),
    sqlc.arg(statement_balance_minor),
    sqlc.arg(created_at)
)
RETURNING id, public_id, budget_id, account_id, reconciled_on, statement_balance_minor,
          adjustment_transaction_id, created_at;

-- name: SetReconciliationAdjustment :exec
UPDATE reconciliations
SET adjustment_transaction_id = (
    SELECT transactions.id FROM transactions
    WHERE transactions.public_id = sqlc.arg(transaction_public_id)
)
WHERE reconciliations.id = sqlc.arg(id);

-- name: FindCategoryByName :one
SELECT id, public_id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND lower(name) = lower(sqlc.arg(name))
  AND is_deleted = 0
LIMIT 1;

-- name: FindCategoryGroupByName :one
SELECT id FROM category_groups
WHERE budget_id = sqlc.arg(budget_id)
  AND lower(name) = lower(sqlc.arg(name))
LIMIT 1;

-- name: CreateCategoryGroup :one
INSERT INTO category_groups (public_id, budget_id, name, sort_order, is_hidden,
                             created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(name), sqlc.arg(sort_order),
    sqlc.arg(is_hidden), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id;

-- name: CreateAdjustmentCategory :one
INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, is_hidden,
                        is_deleted, created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(group_id), sqlc.arg(name),
    sqlc.arg(sort_order), 0, 0, sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id;

-- name: CreateAdjustmentTransaction :one
INSERT INTO transactions (public_id, budget_id, account_id, category_id, occurred_on,
                          amount_minor, memo, state, source, created_by,
                          created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(account_id), sqlc.arg(category_id),
    sqlc.arg(occurred_on), sqlc.arg(amount_minor), sqlc.arg(memo), 'reconciled',
    'adjustment', sqlc.arg(created_by), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id, occurred_on, amount_minor;

-- name: FindCategoryByNameAndGroup :one
SELECT id, public_id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND group_id = sqlc.arg(group_id)
  AND lower(name) = lower(sqlc.arg(name))
  AND is_deleted = 0
LIMIT 1;

-- name: SetAccountPaymentCategory :exec
UPDATE accounts
SET payment_category_id = sqlc.arg(payment_category_id),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND budget_id = sqlc.arg(budget_id);
