-- name: ListAttachments :many
SELECT id, public_id, budget_id, sha256, byte_size, filename, content_type,
       stored_path, created_by, created_at
FROM attachments
WHERE budget_id = sqlc.arg(budget_id)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountAttachments :one
SELECT COUNT(*) AS total FROM attachments WHERE budget_id = sqlc.arg(budget_id);

-- name: GetAttachment :one
SELECT id, public_id, budget_id, sha256, byte_size, filename, content_type,
       stored_path, created_by, created_at
FROM attachments
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: GetAttachmentByID :one
SELECT id, public_id, budget_id, sha256, byte_size, filename, content_type,
       stored_path, created_by, created_at
FROM attachments
WHERE id = sqlc.arg(id);

-- name: GetAttachmentByHash :one
SELECT id, public_id, budget_id, sha256, byte_size, filename, content_type,
       stored_path, created_by, created_at
FROM attachments
WHERE budget_id = sqlc.arg(budget_id)
  AND sha256 = sqlc.arg(sha256);

-- name: CreateAttachment :one
INSERT INTO attachments (public_id, budget_id, sha256, byte_size, filename,
                         content_type, stored_path, created_by, created_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(sha256),
    sqlc.arg(byte_size), sqlc.arg(filename), sqlc.arg(content_type),
    sqlc.arg(stored_path), sqlc.narg(created_by), sqlc.arg(created_at)
)
RETURNING id, public_id, budget_id, sha256, byte_size, filename, content_type,
          stored_path, created_by, created_at;

-- name: DeleteAttachment :execrows
DELETE FROM attachments
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: ListImports :many
SELECT i.id, i.public_id, i.budget_id, i.account_id, a.public_id AS account_public_id,
       a.name AS account_name, i.attachment_id, i.bank, i.account_number, i.status, i.error_code,
       i.error_detail, i.password_used, i.period_start, i.period_end,
       i.opening_minor, i.closing_minor, i.computed_closing_minor, i.row_count,
       i.created_by, i.created_at, i.updated_at
FROM statement_imports i
LEFT JOIN accounts a ON a.id = i.account_id
WHERE i.budget_id = sqlc.arg(budget_id)
  AND (sqlc.narg(status) IS NULL OR i.status = sqlc.narg(status))
ORDER BY i.created_at DESC, i.id DESC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountImports :one
SELECT COUNT(*) AS total
FROM statement_imports i
WHERE i.budget_id = sqlc.arg(budget_id)
  AND (sqlc.narg(status) IS NULL OR i.status = sqlc.narg(status));

-- name: GetImport :one
SELECT i.id, i.public_id, i.budget_id, i.account_id, a.public_id AS account_public_id,
       a.name AS account_name, i.attachment_id, i.bank, i.account_number, i.status, i.error_code,
       i.error_detail, i.password_used, i.period_start, i.period_end,
       i.opening_minor, i.closing_minor, i.computed_closing_minor, i.row_count,
       i.created_by, i.created_at, i.updated_at
FROM statement_imports i
LEFT JOIN accounts a ON a.id = i.account_id
WHERE i.budget_id = sqlc.arg(budget_id)
  AND i.public_id = sqlc.arg(public_id);

-- name: GetImportByID :one
SELECT i.id, i.public_id, i.budget_id, i.account_id, a.public_id AS account_public_id,
       a.name AS account_name, i.attachment_id, i.bank, i.account_number, i.status, i.error_code,
       i.error_detail, i.password_used, i.period_start, i.period_end,
       i.opening_minor, i.closing_minor, i.computed_closing_minor, i.row_count,
       i.created_by, i.created_at, i.updated_at
FROM statement_imports i
LEFT JOIN accounts a ON a.id = i.account_id
WHERE i.id = sqlc.arg(id);

-- name: CreateImport :one
INSERT INTO statement_imports (public_id, budget_id, account_id, attachment_id, bank,
                               status, error_code, error_detail, password_used,
                               period_start, period_end, opening_minor, closing_minor,
                               computed_closing_minor, row_count, created_by,
                               created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.narg(account_id),
    sqlc.narg(attachment_id), sqlc.narg(bank), sqlc.arg(status),
    sqlc.narg(error_code), sqlc.narg(error_detail), sqlc.arg(password_used),
    sqlc.narg(period_start), sqlc.narg(period_end), sqlc.narg(opening_minor),
    sqlc.narg(closing_minor), sqlc.narg(computed_closing_minor), sqlc.arg(row_count),
    sqlc.narg(created_by), sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id, budget_id, account_id, attachment_id, bank, account_number, status,
          error_code, error_detail, password_used, period_start, period_end,
          opening_minor, closing_minor, computed_closing_minor, row_count,
          created_by, created_at, updated_at;

-- name: MarkImportParsed :execrows
UPDATE statement_imports
SET status = 'needs_review', bank = sqlc.arg(bank), account_number = sqlc.narg(account_number),
    error_code = NULL, error_detail = NULL, period_start = sqlc.narg(period_start),
    period_end = sqlc.narg(period_end), opening_minor = sqlc.narg(opening_minor),
    closing_minor = sqlc.narg(closing_minor),
    computed_closing_minor = sqlc.narg(computed_closing_minor),
    row_count = sqlc.arg(row_count), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: MarkImportFailed :execrows
UPDATE statement_imports
SET status = 'failed', error_code = sqlc.arg(error_code),
    error_detail = sqlc.narg(error_detail), row_count = sqlc.arg(row_count),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: MarkImportParsing :execrows
UPDATE statement_imports
SET status = 'parsing', bank = sqlc.narg(bank), error_code = NULL,
    error_detail = NULL,
    password_used = CASE WHEN sqlc.arg(password_used) = 1 THEN 1 ELSE password_used END,
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND status = 'failed';

-- name: MarkImportCommitted :execrows
UPDATE statement_imports
SET status = 'committed', updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND status IN ('needs_review', 'parsing');

-- name: RecoverParsingImports :execrows
UPDATE statement_imports
SET status = 'failed', error_code = 'interrupted',
    error_detail = 'server berhenti saat membaca statement', updated_at = sqlc.arg(updated_at)
WHERE status = 'parsing';

-- name: DeleteImport :execrows
DELETE FROM statement_imports
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: ListStatementRows :many
SELECT r.id, r.import_id, r.line_no, r.posted_at, r.payee_text, r.description,
       r.amount_minor, r.balance_after_minor, r.suggested_category_id,
       sc.public_id AS suggested_category_public_id, r.category_id,
       c.public_id AS category_public_id, r.status,
       r.duplicate_of_transaction_id, dt.public_id AS duplicate_of_public_id,
       dt.occurred_on AS duplicate_posted_at,
       COALESCE(dt.amount_minor, 0) AS duplicate_amount_minor,
       r.transaction_id, t.public_id AS transaction_public_id
FROM statement_rows r
LEFT JOIN categories sc ON sc.id = r.suggested_category_id
LEFT JOIN categories c ON c.id = r.category_id
LEFT JOIN transactions dt ON dt.id = r.duplicate_of_transaction_id
LEFT JOIN transactions t ON t.id = r.transaction_id
WHERE r.import_id = sqlc.arg(import_id)
  AND (sqlc.narg(status) IS NULL OR r.status = sqlc.narg(status))
  AND (sqlc.narg(duplicate) IS NULL
       OR (sqlc.narg(duplicate) = 1 AND r.duplicate_of_transaction_id IS NOT NULL)
       OR (sqlc.narg(duplicate) = 0 AND r.duplicate_of_transaction_id IS NULL))
ORDER BY r.line_no
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountStatementRows :one
SELECT COUNT(*) AS total
FROM statement_rows r
WHERE r.import_id = sqlc.arg(import_id)
  AND (sqlc.narg(status) IS NULL OR r.status = sqlc.narg(status))
  AND (sqlc.narg(duplicate) IS NULL
       OR (sqlc.narg(duplicate) = 1 AND r.duplicate_of_transaction_id IS NOT NULL)
       OR (sqlc.narg(duplicate) = 0 AND r.duplicate_of_transaction_id IS NULL));

-- name: RowStatusCounts :one
SELECT
    CAST(COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) AS INTEGER) AS pending,
    CAST(COALESCE(SUM(CASE WHEN status = 'accepted' THEN 1 ELSE 0 END), 0) AS INTEGER) AS accepted,
    CAST(COALESCE(SUM(CASE WHEN status = 'skipped' THEN 1 ELSE 0 END), 0) AS INTEGER) AS skipped,
    CAST(COALESCE(SUM(CASE WHEN duplicate_of_transaction_id IS NOT NULL THEN 1 ELSE 0 END), 0) AS INTEGER) AS duplicates,
    CAST(COALESCE(SUM(CASE WHEN balance_after_minor IS NULL THEN 1 ELSE 0 END), 0) AS INTEGER) AS null_balance,
    COUNT(*) AS total
FROM statement_rows
WHERE import_id = sqlc.arg(import_id);

-- name: ListRowsForCommit :many
SELECT r.id, r.line_no, r.posted_at, r.payee_text, r.description, r.amount_minor,
       r.category_id, c.public_id AS category_public_id,
       r.duplicate_of_transaction_id
FROM statement_rows r
LEFT JOIN categories c ON c.id = r.category_id
WHERE r.import_id = sqlc.arg(import_id)
  AND (r.status = 'accepted' OR (sqlc.arg(include_pending) = 1 AND r.status = 'pending'))
ORDER BY r.line_no;

-- name: ListAllRowsForDedupe :many
SELECT r.id, r.line_no, r.posted_at, r.description, r.payee_text,
       r.amount_minor, r.balance_after_minor, r.duplicate_of_transaction_id
FROM statement_rows r
WHERE r.import_id = sqlc.arg(import_id)
ORDER BY r.line_no;

-- name: DeleteStatementRows :exec
DELETE FROM statement_rows WHERE import_id = sqlc.arg(import_id);

-- name: InsertStatementRow :one
INSERT INTO statement_rows (import_id, line_no, posted_at, payee_text, description,
                            amount_minor, balance_after_minor,
                            suggested_category_id, category_id, status)
VALUES (
    sqlc.arg(import_id), sqlc.arg(line_no), sqlc.arg(posted_at),
    sqlc.arg(payee_text), sqlc.arg(description), sqlc.arg(amount_minor),
    sqlc.narg(balance_after_minor), sqlc.narg(suggested_category_id),
    sqlc.narg(category_id), sqlc.arg(status)
)
RETURNING id;

-- name: UpdateStatementRowReview :execrows
UPDATE statement_rows
SET status = sqlc.arg(status),
    category_id = CASE WHEN sqlc.narg(category_id) IS NULL THEN category_id
                       ELSE sqlc.narg(category_id) END
WHERE import_id = sqlc.arg(import_id)
  AND line_no = sqlc.arg(line_no);

-- name: SetStatementRowTransaction :exec
UPDATE statement_rows SET transaction_id = sqlc.arg(transaction_id)
WHERE id = sqlc.arg(id);

-- name: SetStatementRowDuplicate :exec
UPDATE statement_rows
SET status = 'skipped', duplicate_of_transaction_id = sqlc.arg(duplicate_of_transaction_id)
WHERE id = sqlc.arg(id);

-- name: ExistingTransactionCandidates :many
SELECT t.id, t.public_id, t.occurred_on, t.amount_minor, t.memo,
       COALESCE(p.name, '') AS payee_name
FROM transactions t
LEFT JOIN payees p ON p.id = t.payee_id
WHERE t.budget_id = sqlc.arg(budget_id)
  AND t.account_id = sqlc.arg(account_id)
  AND t.deleted_at IS NULL
  AND t.parent_id IS NULL
  AND ABS(t.amount_minor) = sqlc.arg(abs_amount)
  AND t.occurred_on >= sqlc.arg(date_from)
  AND t.occurred_on <= sqlc.arg(date_to);

-- name: PreviousImportCandidates :many
SELECT t.id, t.public_id, t.occurred_on, t.amount_minor, t.memo,
       COALESCE(p.name, '') AS payee_name
FROM statement_rows r
JOIN statement_imports i ON i.id = r.import_id
JOIN transactions t ON t.id = r.transaction_id
LEFT JOIN payees p ON p.id = t.payee_id
WHERE i.budget_id = sqlc.arg(budget_id)
  AND i.id <> sqlc.arg(import_id)
  AND i.status = 'committed'
  AND i.account_id = sqlc.arg(account_id)
  AND ABS(r.amount_minor) = sqlc.arg(abs_amount)
  AND r.posted_at >= sqlc.arg(date_from)
  AND r.posted_at <= sqlc.arg(date_to);

-- name: FindPayeeByName :one
SELECT id, public_id, last_category_id FROM payees
WHERE budget_id = sqlc.arg(budget_id)
  AND lower(name) = lower(sqlc.arg(name))
LIMIT 1;

-- name: CreatePayee :one
INSERT INTO payees (public_id, budget_id, name, last_category_id, ignored,
                    created_at, updated_at)
VALUES (
    sqlc.arg(public_id), sqlc.arg(budget_id), sqlc.arg(name),
    sqlc.narg(last_category_id), 0, sqlc.arg(created_at), sqlc.arg(updated_at)
)
RETURNING id, public_id;

-- name: AccountRef :one
SELECT id, public_id, name, kind, opening_balance_minor
FROM accounts
WHERE budget_id = sqlc.arg(budget_id)
  AND public_id = sqlc.arg(public_id);

-- name: AccountBalance :one
SELECT a.opening_balance_minor + COALESCE(SUM(t.amount_minor), 0) AS balance,
       COUNT(t.id) AS transaction_count
FROM accounts a
LEFT JOIN transactions t ON t.account_id = a.id AND t.deleted_at IS NULL
WHERE a.id = sqlc.arg(id)
GROUP BY a.id;

-- name: SetAccountOpening :exec
UPDATE accounts SET opening_balance_minor = sqlc.arg(opening_balance_minor),
                    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: ListPayeeCategories :many
SELECT id, name, last_category_id FROM payees
WHERE budget_id = sqlc.arg(budget_id);

-- name: ListCategoryRefs :many
SELECT id, public_id, name FROM categories
WHERE budget_id = sqlc.arg(budget_id)
  AND is_deleted = 0;
