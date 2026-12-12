-- +goose Up
CREATE TABLE budget_assignments (
    budget_id     INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    month         TEXT    NOT NULL CHECK (month GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    category_id   INTEGER NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
    amount_minor  INTEGER NOT NULL,
    updated_at    TEXT    NOT NULL,
    PRIMARY KEY (budget_id, month, category_id)
);

CREATE INDEX budget_assignments_budget_month ON budget_assignments (budget_id, month);
CREATE INDEX budget_assignments_category ON budget_assignments (category_id);

CREATE TABLE category_targets (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id   INTEGER NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
    cadence       TEXT    NOT NULL CHECK (cadence IN ('weekly', 'monthly', 'yearly', 'custom', 'by_date')),
    behavior      TEXT    NOT NULL CHECK (behavior IN ('set_aside', 'refill', 'have_balance')),
    amount_minor  INTEGER NOT NULL CHECK (amount_minor >= 0),
    due_day       INTEGER,
    due_month     INTEGER CHECK (due_month IS NULL OR (due_month BETWEEN 1 AND 12)),
    due_date      TEXT,
    repeat_months INTEGER CHECK (repeat_months IS NULL OR repeat_months > 0),
    start_month   TEXT,
    end_month     TEXT,
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL
);

CREATE UNIQUE INDEX category_targets_active_unique
    ON category_targets (category_id) WHERE end_month IS NULL;
CREATE INDEX category_targets_category ON category_targets (category_id);

CREATE TABLE target_snoozes (
    category_id INTEGER NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
    month       TEXT    NOT NULL CHECK (month GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    created_at  TEXT    NOT NULL,
    PRIMARY KEY (category_id, month)
);

CREATE INDEX target_snoozes_month ON target_snoozes (month);

ALTER TABLE accounts ADD COLUMN payment_category_id INTEGER
    REFERENCES categories (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE accounts DROP COLUMN payment_category_id;
DROP INDEX target_snoozes_month;
DROP TABLE target_snoozes;
DROP INDEX category_targets_category;
DROP INDEX category_targets_active_unique;
DROP TABLE category_targets;
DROP INDEX budget_assignments_category;
DROP INDEX budget_assignments_budget_month;
DROP TABLE budget_assignments;
