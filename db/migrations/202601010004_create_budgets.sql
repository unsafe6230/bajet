-- +goose Up
CREATE TABLE budgets (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id   TEXT    NOT NULL UNIQUE,
    name        TEXT    NOT NULL,
    currency    TEXT    NOT NULL DEFAULT 'IDR' CHECK (length(currency) = 3),
    timezone    TEXT    NOT NULL DEFAULT 'Asia/Jakarta',
    first_month TEXT    NOT NULL,
    created_by  INTEGER NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at  TEXT    NOT NULL,
    updated_at  TEXT    NOT NULL
);

CREATE TABLE budget_members (
    budget_id  INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       TEXT    NOT NULL CHECK (role IN ('owner', 'member')),
    created_at TEXT    NOT NULL,
    PRIMARY KEY (budget_id, user_id)
);

CREATE INDEX budget_members_user_id ON budget_members (user_id);

-- +goose Down
DROP INDEX budget_members_user_id;
DROP TABLE budget_members;
DROP TABLE budgets;
