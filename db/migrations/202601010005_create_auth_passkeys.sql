-- +goose Up
CREATE TABLE auth_passkeys (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    credential_id   BLOB    NOT NULL UNIQUE,
    name            TEXT    NOT NULL,
    credential_json TEXT    NOT NULL,
    created_at      TEXT    NOT NULL,
    last_used_at    TEXT
);

CREATE INDEX auth_passkeys_user_id ON auth_passkeys (user_id);

-- +goose Down
DROP INDEX auth_passkeys_user_id;
DROP TABLE auth_passkeys;
