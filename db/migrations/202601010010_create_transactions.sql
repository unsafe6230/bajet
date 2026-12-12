-- +goose Up
CREATE TABLE transactions (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id         TEXT    NOT NULL UNIQUE,
    budget_id         INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    account_id        INTEGER NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    payee_id          INTEGER REFERENCES payees (id) ON DELETE SET NULL,
    category_id       INTEGER REFERENCES categories (id) ON DELETE RESTRICT,
    occurred_on       TEXT    NOT NULL CHECK (length(occurred_on) = 10),
    amount_minor      INTEGER NOT NULL CHECK (amount_minor <> 0),
    memo              TEXT    NOT NULL DEFAULT '',
    state             TEXT    NOT NULL DEFAULT 'uncleared' CHECK (state IN ('uncleared', 'cleared', 'reconciled')),
    source            TEXT    NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'import', 'scheduled', 'adjustment')),
    transfer_group_id TEXT,
    parent_id         INTEGER REFERENCES transactions (id) ON DELETE CASCADE,
    import_row_id     INTEGER,
    created_by        INTEGER REFERENCES users (id) ON DELETE RESTRICT,
    created_at        TEXT    NOT NULL,
    updated_at        TEXT    NOT NULL,
    deleted_at        TEXT
);

CREATE INDEX transactions_budget_date ON transactions (budget_id, occurred_on);
CREATE INDEX transactions_account_date ON transactions (account_id, occurred_on);
CREATE INDEX transactions_import_row ON transactions (import_row_id);
CREATE INDEX transactions_transfer_group ON transactions (transfer_group_id);
CREATE INDEX transactions_parent ON transactions (parent_id);

-- +goose Down
DROP INDEX transactions_parent;
DROP INDEX transactions_transfer_group;
DROP INDEX transactions_import_row;
DROP INDEX transactions_account_date;
DROP INDEX transactions_budget_date;
DROP TABLE transactions;
