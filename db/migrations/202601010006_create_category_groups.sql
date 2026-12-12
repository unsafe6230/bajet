-- +goose Up
CREATE TABLE category_groups (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id  TEXT    NOT NULL UNIQUE,
    budget_id  INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    name       TEXT    NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_hidden  INTEGER NOT NULL DEFAULT 0 CHECK (is_hidden IN (0, 1)),
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL
);

CREATE INDEX category_groups_budget_order ON category_groups (budget_id, sort_order, id);

-- +goose Down
DROP INDEX category_groups_budget_order;
DROP TABLE category_groups;
