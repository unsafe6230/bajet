-- +goose Up
CREATE TABLE reminders (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id      TEXT    NOT NULL UNIQUE,
    budget_id      INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    title          TEXT    NOT NULL,
    notes          TEXT    NOT NULL DEFAULT '',
    due_on         TEXT    NOT NULL CHECK (length(due_on) = 10),
    recurrence     TEXT    NOT NULL DEFAULT 'none'
                   CHECK (recurrence IN ('none', 'daily', 'weekly', 'monthly', 'yearly')),
    repeat_every   INTEGER NOT NULL DEFAULT 1 CHECK (repeat_every BETWEEN 1 AND 120),
    lead_days      INTEGER NOT NULL DEFAULT 7 CHECK (lead_days BETWEEN 0 AND 365),
    amount_minor   INTEGER NOT NULL DEFAULT 0 CHECK (amount_minor >= 0),
    category_id    INTEGER REFERENCES categories (id) ON DELETE SET NULL,
    is_active      INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    last_done_on   TEXT,
    completed_at   TEXT,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);

CREATE INDEX reminders_budget_due ON reminders (budget_id, due_on);
CREATE INDEX reminders_category ON reminders (category_id);

-- +goose Down
DROP INDEX reminders_category;
DROP INDEX reminders_budget_due;
DROP TABLE reminders;
