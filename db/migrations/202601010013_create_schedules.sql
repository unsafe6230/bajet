-- +goose Up
CREATE TABLE schedules (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id      TEXT    NOT NULL UNIQUE,
    budget_id      INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    account_id     INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    payee_id       INTEGER REFERENCES payees (id) ON DELETE SET NULL,
    category_id    INTEGER REFERENCES categories (id) ON DELETE RESTRICT,
    name           TEXT    NOT NULL,
    amount_minor   INTEGER NOT NULL CHECK (amount_minor <> 0),
    memo           TEXT    NOT NULL DEFAULT '',
    frequency      TEXT    NOT NULL CHECK (frequency IN ('weekly', 'monthly', 'yearly')),
    due_on         TEXT    NOT NULL CHECK (length(due_on) = 10),
    is_active      INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    last_posted_on TEXT,
    posted_month   TEXT,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);

CREATE INDEX schedules_budget_due ON schedules (budget_id, due_on);

-- +goose Down
DROP INDEX schedules_budget_due;
DROP TABLE schedules;
