-- +goose Up
ALTER TABLE statement_imports ADD COLUMN account_number TEXT;

-- +goose Down
ALTER TABLE statement_imports DROP COLUMN account_number;
