-- name: ListTransactions :many
WITH ledger AS (
    SELECT t.id, t.public_id, t.account_id, a.public_id AS account_public_id,
           t.payee_id, p.public_id AS payee_public_id,
           t.category_id, c.public_id AS category_public_id,
           t.occurred_on, t.amount_minor, t.memo, t.state, t.source,
           t.transfer_group_id, t.parent_id, t.created_at, t.updated_at,
           a.opening_balance_minor + SUM(t.amount_minor) OVER (
               PARTITION BY t.account_id ORDER BY t.occurred_on, t.id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ) AS balance_after
    FROM transactions t
    JOIN accounts a ON a.id = t.account_id
    LEFT JOIN payees p ON p.id = t.payee_id
    LEFT JOIN categories c ON c.id = t.category_id
    WHERE t.budget_id = sqlc.arg(budget_id)
      AND t.deleted_at IS NULL
      AND t.parent_id IS NULL
)
SELECT * FROM ledger
WHERE (sqlc.narg(account_id) IS NULL OR account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category_id) IS NULL OR category_id = sqlc.narg(category_id))
  AND (sqlc.narg(month) IS NULL OR substr(occurred_on, 1, 7) = sqlc.narg(month))
  AND (sqlc.narg(state) IS NULL OR state = sqlc.narg(state))
  AND (sqlc.narg(q) IS NULL OR memo LIKE '%' || sqlc.narg(q) || '%')
ORDER BY occurred_on DESC, id DESC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountTransactions :one
SELECT COUNT(*) AS total
FROM transactions t
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.deleted_at IS NULL
  AND t.parent_id IS NULL
  AND (sqlc.narg(account_id) IS NULL OR t.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category_id) IS NULL OR t.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(month) IS NULL OR substr(t.occurred_on, 1, 7) = sqlc.narg(month))
  AND (sqlc.narg(state) IS NULL OR t.state = sqlc.narg(state))
  AND (sqlc.narg(q) IS NULL OR t.memo LIKE '%' || sqlc.narg(q) || '%');

-- name: GetTransaction :one
SELECT t.id, t.public_id, t.account_id, a.public_id AS account_public_id,
       t.payee_id, p.public_id AS payee_public_id,
       t.category_id, c.public_id AS category_public_id,
       t.occurred_on, t.amount_minor, t.memo, t.state, t.source,
       t.transfer_group_id, t.parent_id, t.created_at, t.updated_at
FROM transactions t
JOIN accounts a ON a.id = t.account_id
LEFT JOIN payees p ON p.id = t.payee_id
LEFT JOIN categories c ON c.id = t.category_id
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.public_id = sqlc.arg(public_id)
  AND t.deleted_at IS NULL;

-- name: ListSplits :many
SELECT s.id, s.budget_id, s.transaction_id, s.category_id,
       c.public_id AS category_public_id, s.amount_minor, s.memo, s.created_at
FROM transaction_splits s
JOIN categories c ON c.id = s.category_id
WHERE s.transaction_id = sqlc.arg(transaction_id)
ORDER BY s.id;

-- name: CreateTransaction :one
INSERT INTO transactions (public_id, budget_id, account_id, payee_id, category_id,
                          occurred_on, amount_minor, memo, state, source,
                          transfer_group_id, parent_id, created_by,
                          created_at, updated_at)
VALUES (
    sqlc.arg(public_id),
    sqlc.arg(budget_id),
    sqlc.arg(account_id),
    sqlc.narg(payee_id),
    sqlc.narg(category_id),
    sqlc.arg(occurred_on),
    sqlc.arg(amount_minor),
    sqlc.arg(memo),
    sqlc.arg(state),
    sqlc.arg(source),
    sqlc.narg(transfer_group_id),
    sqlc.narg(parent_id),
    sqlc.narg(created_by),
    sqlc.arg(created_at),
    sqlc.arg(updated_at)
)
RETURNING id, public_id, account_id, payee_id, category_id, occurred_on, amount_minor,
          memo, state, source, transfer_group_id, parent_id, created_at, updated_at;

-- name: UpdateTransaction :execrows
UPDATE transactions
SET account_id  = sqlc.arg(account_id),
    payee_id    = sqlc.narg(payee_id),
    category_id = sqlc.narg(category_id),
    occurred_on = sqlc.arg(occurred_on),
    amount_minor = sqlc.arg(amount_minor),
    memo        = sqlc.arg(memo),
    state       = sqlc.arg(state),
    updated_at  = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: SoftDeleteTransaction :execrows
UPDATE transactions
SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND deleted_at IS NULL;

-- name: DeleteChildren :exec
DELETE FROM transaction_splits WHERE transaction_id = sqlc.arg(transaction_id);

-- name: CreateSplit :one
INSERT INTO transaction_splits (budget_id, transaction_id, category_id, amount_minor, memo, created_at)
VALUES (
    sqlc.arg(budget_id), sqlc.arg(transaction_id), sqlc.arg(category_id),
    sqlc.arg(amount_minor), sqlc.arg(memo), sqlc.arg(created_at)
)
RETURNING id, budget_id, transaction_id, category_id, amount_minor, memo, created_at;

-- name: TransferRows :many
SELECT t.id, t.public_id, t.account_id, t.category_id,
       c.public_id AS category_public_id, t.amount_minor, t.memo, t.occurred_on, t.state
FROM transactions t
LEFT JOIN categories c ON c.id = t.category_id
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.transfer_group_id = sqlc.arg(transfer_group_id)
  AND t.deleted_at IS NULL
ORDER BY t.id;

-- name: UpdateTransferGroup :execrows
UPDATE transactions
SET occurred_on = sqlc.arg(occurred_on),
    memo        = sqlc.arg(memo),
    state       = sqlc.arg(state),
    amount_minor = CASE WHEN amount_minor > 0 THEN sqlc.arg(magnitude) ELSE -sqlc.arg(magnitude) END,
    updated_at  = sqlc.arg(updated_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND transfer_group_id = sqlc.arg(transfer_group_id)
  AND deleted_at IS NULL;

-- name: SoftDeleteTransferGroup :execrows
UPDATE transactions
SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE budget_id = sqlc.arg(budget_id)
  AND transfer_group_id = sqlc.arg(transfer_group_id)
  AND deleted_at IS NULL;

-- name: AccountRef :one
SELECT id, public_id, kind FROM accounts
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: PayeeRef :one
SELECT id FROM payees
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: CategoryRef :one
SELECT id FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id)
  AND is_deleted = 0;

-- name: SetPayeeLastCategory :exec
UPDATE payees
SET last_category_id = sqlc.arg(category_id), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(payee_id)
  AND budget_id = sqlc.arg(budget_id);
