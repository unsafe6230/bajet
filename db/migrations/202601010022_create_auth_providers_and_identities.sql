-- +goose Up
CREATE TABLE site_settings (
    id                  INTEGER PRIMARY KEY CHECK (id = 1),
    public_registration INTEGER NOT NULL DEFAULT 0 CHECK (public_registration IN (0, 1)),
    updated_at          TEXT    NOT NULL
);

CREATE TABLE auth_providers (
    provider          TEXT    PRIMARY KEY CHECK (provider IN ('oidc', 'google', 'apple')),
    enabled           INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    client_id         TEXT    NOT NULL DEFAULT '',
    client_secret     TEXT    NOT NULL DEFAULT '',
    issuer_url        TEXT    NOT NULL DEFAULT '',
    scopes            TEXT    NOT NULL DEFAULT '',
    apple_team_id     TEXT    NOT NULL DEFAULT '',
    apple_key_id      TEXT    NOT NULL DEFAULT '',
    apple_private_key TEXT    NOT NULL DEFAULT '',
    created_at        TEXT    NOT NULL,
    updated_at        TEXT    NOT NULL
);

CREATE TABLE auth_identities (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider   TEXT    NOT NULL,
    subject    TEXT    NOT NULL,
    email      TEXT    NOT NULL DEFAULT '',
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    UNIQUE (provider, subject)
);

CREATE INDEX auth_identities_user_id ON auth_identities (user_id);

-- +goose Down
DROP INDEX auth_identities_user_id;
DROP TABLE auth_identities;
DROP TABLE auth_providers;
DROP TABLE site_settings;
