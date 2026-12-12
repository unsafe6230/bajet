-- +goose Up
CREATE TABLE categories (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id  TEXT    NOT NULL UNIQUE,
    budget_id  INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    group_id   INTEGER NOT NULL REFERENCES category_groups (id) ON DELETE RESTRICT,
    name       TEXT    NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_hidden  INTEGER NOT NULL DEFAULT 0 CHECK (is_hidden IN (0, 1)),
    is_deleted INTEGER NOT NULL DEFAULT 0 CHECK (is_deleted IN (0, 1)),
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL
);

CREATE INDEX categories_group_order ON categories (group_id, sort_order, id);
CREATE INDEX categories_budget_active ON categories (budget_id, is_deleted);

-- +goose Down
DROP INDEX categories_budget_active;
DROP INDEX categories_group_order;
DROP TABLE categories;
