-- name: GetBudgetByRef :one
SELECT id, public_id, name, currency, timezone, first_month, created_at, updated_at
FROM budgets
WHERE public_id = sqlc.arg(ref) OR lower(name) = lower(sqlc.arg(ref))
ORDER BY id
LIMIT 1;

-- name: ListExportAccounts :many
SELECT a.id, a.public_id, a.name, a.kind, a.opening_balance_minor,
       a.is_on_budget, a.is_closed, a.sort_order,
       c.public_id AS payment_category_public_id,
       a.created_at, a.updated_at
FROM accounts a
LEFT JOIN categories c ON c.id = a.payment_category_id
WHERE a.budget_id = sqlc.arg(budget_id)
ORDER BY a.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportCategories :many
SELECT c.id, c.public_id, g.public_id AS group_public_id, g.name AS group_name,
       c.name, c.sort_order, c.is_hidden, c.is_deleted, c.created_at, c.updated_at
FROM categories c
JOIN category_groups g ON g.id = c.group_id
WHERE c.budget_id = sqlc.arg(budget_id)
ORDER BY c.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportPayees :many
SELECT p.id, p.public_id, p.name, c.public_id AS last_category_public_id,
       p.ignored, p.created_at, p.updated_at
FROM payees p
LEFT JOIN categories c ON c.id = p.last_category_id
WHERE p.budget_id = sqlc.arg(budget_id)
ORDER BY p.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportTransactions :many
SELECT t.id, t.public_id, a.public_id AS account_public_id,
       p.public_id AS payee_public_id, c.public_id AS category_public_id,
       t.occurred_on, t.amount_minor, t.memo, t.state, t.source,
       t.transfer_group_id, parent.public_id AS parent_public_id,
       t.import_row_id, t.created_at, t.updated_at, t.deleted_at
FROM transactions t
JOIN accounts a ON a.id = t.account_id
LEFT JOIN payees p ON p.id = t.payee_id
LEFT JOIN categories c ON c.id = t.category_id
LEFT JOIN transactions parent ON parent.id = t.parent_id
WHERE t.budget_id = sqlc.arg(budget_id)
ORDER BY t.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportSplits :many
SELECT s.id, t.public_id AS transaction_public_id,
       c.public_id AS category_public_id, s.amount_minor, s.memo, s.created_at
FROM transaction_splits s
JOIN transactions t ON t.id = s.transaction_id
JOIN categories c ON c.id = s.category_id
WHERE s.budget_id = sqlc.arg(budget_id)
ORDER BY s.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportAssignments :many
SELECT ba.month, c.public_id AS category_public_id, ba.amount_minor, ba.updated_at
FROM budget_assignments ba
JOIN categories c ON c.id = ba.category_id
WHERE ba.budget_id = sqlc.arg(budget_id)
ORDER BY ba.month, c.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportTargets :many
SELECT t.id, c.public_id AS category_public_id, t.cadence, t.behavior,
       t.amount_minor, t.due_day, t.due_month, t.due_date, t.repeat_months,
       t.start_month, t.end_month, t.created_at, t.updated_at
FROM category_targets t
JOIN categories c ON c.id = t.category_id
WHERE c.budget_id = sqlc.arg(budget_id)
ORDER BY t.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportImports :many
SELECT i.id, i.public_id, a.public_id AS account_public_id, i.bank,
       i.account_number, i.status, i.error_code, i.error_detail, i.password_used,
       i.period_start, i.period_end, i.opening_minor, i.closing_minor,
       i.computed_closing_minor, i.row_count, i.created_at, i.updated_at
FROM statement_imports i
LEFT JOIN accounts a ON a.id = i.account_id
WHERE i.budget_id = sqlc.arg(budget_id)
ORDER BY i.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: ListExportImportRows :many
SELECT r.id, i.public_id AS import_public_id, r.line_no, r.posted_at,
       r.payee_text, r.description, r.amount_minor, r.balance_after_minor,
       r.status, t.public_id AS transaction_public_id,
       c.public_id AS category_public_id, s.public_id AS suggested_category_public_id,
       d.public_id AS duplicate_of_public_id
FROM statement_rows r
JOIN statement_imports i ON i.id = r.import_id
LEFT JOIN transactions t ON t.id = r.transaction_id
LEFT JOIN categories c ON c.id = r.category_id
LEFT JOIN categories s ON s.id = r.suggested_category_id
LEFT JOIN transactions d ON d.id = r.duplicate_of_transaction_id
WHERE i.budget_id = sqlc.arg(budget_id)
ORDER BY r.id
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);
