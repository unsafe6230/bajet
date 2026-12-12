-- +goose Up
CREATE TABLE transaction_splits (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    budget_id      INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    transaction_id INTEGER NOT NULL REFERENCES transactions (id) ON DELETE CASCADE,
    category_id    INTEGER NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    amount_minor   INTEGER NOT NULL CHECK (amount_minor <> 0),
    memo           TEXT    NOT NULL DEFAULT '',
    created_at     TEXT    NOT NULL
);

CREATE INDEX transaction_splits_transaction ON transaction_splits (transaction_id);

-- +goose Down
DROP INDEX transaction_splits_transaction;
DROP TABLE transaction_splits;
