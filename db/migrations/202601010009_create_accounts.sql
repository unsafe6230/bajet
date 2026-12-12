-- +goose Up
CREATE TABLE accounts (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id             TEXT    NOT NULL UNIQUE,
    budget_id             INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    name                  TEXT    NOT NULL,
    kind                  TEXT    NOT NULL CHECK (kind IN ('checking', 'savings', 'cash', 'credit_card', 'loan', 'tracking')),
    opening_balance_minor INTEGER NOT NULL DEFAULT 0,
    is_on_budget          INTEGER NOT NULL DEFAULT 1 CHECK (is_on_budget IN (0, 1)),
    is_closed             INTEGER NOT NULL DEFAULT 0 CHECK (is_closed IN (0, 1)),
    sort_order            INTEGER NOT NULL DEFAULT 0,
    created_at            TEXT    NOT NULL,
    updated_at            TEXT    NOT NULL
);

CREATE UNIQUE INDEX accounts_budget_name_unique ON accounts (budget_id, lower(name));

-- +goose Down
DROP INDEX accounts_budget_name_unique;
DROP TABLE accounts;
