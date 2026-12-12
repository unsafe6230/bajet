-- +goose Up
CREATE TABLE budget_assignments (
    month       TEXT    NOT NULL,
    category_id INTEGER NOT NULL,
    amount_minor INTEGER NOT NULL DEFAULT 0,
    updated_at  TEXT    NOT NULL,
    PRIMARY KEY (month, category_id)
);

-- +goose Down
DROP TABLE budget_assignments;
