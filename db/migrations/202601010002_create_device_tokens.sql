-- +goose Up
CREATE TABLE device_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id    TEXT    NOT NULL UNIQUE,
    user_id      INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         TEXT    NOT NULL,
    platform     TEXT    NOT NULL CHECK (platform IN ('web', 'desktop', 'android', 'ios', 'cli')),
    token_hash   TEXT    NOT NULL UNIQUE,
    scopes       TEXT    NOT NULL DEFAULT '',
    created_at   TEXT    NOT NULL,
    last_used_at TEXT,
    revoked_at   TEXT
);

CREATE INDEX device_tokens_user_id ON device_tokens (user_id);

-- +goose Down
DROP INDEX device_tokens_user_id;
DROP TABLE device_tokens;
