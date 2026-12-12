-- +goose Up
CREATE TABLE payees (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id        TEXT    NOT NULL UNIQUE,
    budget_id        INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    name             TEXT    NOT NULL,
    last_category_id INTEGER REFERENCES categories (id) ON DELETE SET NULL,
    ignored          INTEGER NOT NULL DEFAULT 0 CHECK (ignored IN (0, 1)),
    created_at       TEXT    NOT NULL,
    updated_at       TEXT    NOT NULL
);

CREATE UNIQUE INDEX payees_budget_name_unique ON payees (budget_id, lower(name));

-- +goose Down
DROP INDEX payees_budget_name_unique;
DROP TABLE payees;
