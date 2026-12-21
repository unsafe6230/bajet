-- +goose Up
-- P15: riwayat undo bercabang per anggaran, tanpa impor.
CREATE TABLE undo_nodes (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id      TEXT    NOT NULL UNIQUE,
    budget_id      INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    parent_id      INTEGER REFERENCES undo_nodes (id) ON DELETE CASCADE,
    actor_user_id  INTEGER REFERENCES users (id) ON DELETE SET NULL,
    action         TEXT    NOT NULL,
    label_key      TEXT    NOT NULL,
    label_params   TEXT    NOT NULL DEFAULT '{}',
    target         TEXT    NOT NULL DEFAULT '',
    inverse_patch  TEXT    NOT NULL,
    forward_patch  TEXT    NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    depth          INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT    NOT NULL
);

CREATE INDEX undo_nodes_budget_created ON undo_nodes (budget_id, created_at, id);
CREATE INDEX undo_nodes_parent ON undo_nodes (parent_id);

CREATE TABLE undo_heads (
    budget_id     INTEGER PRIMARY KEY REFERENCES budgets (id) ON DELETE CASCADE,
    head_node_id  INTEGER REFERENCES undo_nodes (id) ON DELETE SET NULL,
    redo_child_id INTEGER REFERENCES undo_nodes (id) ON DELETE SET NULL,
    updated_at    TEXT    NOT NULL,
    updated_by    INTEGER REFERENCES users (id) ON DELETE SET NULL
);

-- +goose Down
DROP TABLE undo_heads;
DROP TABLE undo_nodes;
