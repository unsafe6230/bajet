-- name: CountBackupRows :one
SELECT
    (SELECT COUNT(*) FROM transactions)  AS transactions,
    (SELECT COUNT(*) FROM accounts)      AS accounts,
    (SELECT COUNT(*) FROM categories)    AS categories,
    (SELECT COUNT(*) FROM statement_imports) AS imports;
