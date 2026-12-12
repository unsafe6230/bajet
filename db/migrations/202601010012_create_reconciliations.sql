-- +goose Up
CREATE TABLE reconciliations (
    id                        INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id                 TEXT    NOT NULL UNIQUE,
    budget_id                 INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    account_id                INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    reconciled_on             TEXT    NOT NULL CHECK (length(reconciled_on) = 10),
    statement_balance_minor   INTEGER NOT NULL,
    adjustment_transaction_id INTEGER REFERENCES transactions (id) ON DELETE SET NULL,
    created_at                TEXT    NOT NULL
);

CREATE UNIQUE INDEX reconciliations_account_date_balance
    ON reconciliations (account_id, reconciled_on, statement_balance_minor);

-- +goose Down
DROP INDEX reconciliations_account_date_balance;
DROP TABLE reconciliations;
