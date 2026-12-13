-- +goose Up
CREATE TABLE attachments (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id    TEXT    NOT NULL UNIQUE,
    budget_id    INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    sha256       TEXT    NOT NULL,
    byte_size    INTEGER NOT NULL CHECK (byte_size >= 0),
    filename     TEXT    NOT NULL,
    content_type TEXT    NOT NULL,
    stored_path  TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at   TEXT    NOT NULL,
    UNIQUE (budget_id, sha256)
);

CREATE INDEX attachments_budget_created ON attachments (budget_id, created_at);

CREATE TABLE statement_imports (
    id                     INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id              TEXT    NOT NULL UNIQUE,
    budget_id              INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    account_id             INTEGER REFERENCES accounts (id) ON DELETE SET NULL,
    attachment_id          INTEGER REFERENCES attachments (id) ON DELETE SET NULL,
    bank                   TEXT,
    status                 TEXT    NOT NULL CHECK (status IN ('parsing', 'needs_review', 'committed', 'failed')),
    error_code             TEXT,
    error_detail           TEXT,
    password_used          INTEGER NOT NULL DEFAULT 0 CHECK (password_used IN (0, 1)),
    period_start           TEXT,
    period_end             TEXT,
    opening_minor          INTEGER,
    closing_minor          INTEGER,
    computed_closing_minor INTEGER,
    row_count              INTEGER NOT NULL DEFAULT 0,
    created_by             INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at             TEXT    NOT NULL,
    updated_at             TEXT    NOT NULL
);

CREATE INDEX statement_imports_budget_created ON statement_imports (budget_id, created_at);
CREATE INDEX statement_imports_status ON statement_imports (status);

CREATE TABLE statement_rows (
    id                           INTEGER PRIMARY KEY AUTOINCREMENT,
    import_id                    INTEGER NOT NULL REFERENCES statement_imports (id) ON DELETE CASCADE,
    line_no                      INTEGER NOT NULL,
    posted_at                    TEXT    NOT NULL,
    payee_text                   TEXT    NOT NULL DEFAULT '',
    description                  TEXT    NOT NULL DEFAULT '',
    amount_minor                 INTEGER NOT NULL,
    balance_after_minor          INTEGER,
    suggested_category_id        INTEGER REFERENCES categories (id) ON DELETE SET NULL,
    category_id                  INTEGER REFERENCES categories (id) ON DELETE SET NULL,
    status                       TEXT    NOT NULL CHECK (status IN ('pending', 'accepted', 'skipped')),
    duplicate_of_transaction_id  INTEGER REFERENCES transactions (id) ON DELETE SET NULL,
    transaction_id               INTEGER REFERENCES transactions (id) ON DELETE SET NULL,
    UNIQUE (import_id, line_no)
);

CREATE INDEX statement_rows_import_status ON statement_rows (import_id, status);
CREATE INDEX statement_rows_transaction ON statement_rows (transaction_id);

-- +goose Down
DROP INDEX statement_rows_transaction;
DROP INDEX statement_rows_import_status;
DROP TABLE statement_rows;
DROP INDEX statement_imports_status;
DROP INDEX statement_imports_budget_created;
DROP TABLE statement_imports;
DROP INDEX attachments_budget_created;
DROP TABLE attachments;
