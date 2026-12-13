-- +goose Up
-- P6 narrows the platforms to the four shipped clients and gives a device its
-- pairing metadata. SQLite cannot alter a CHECK constraint, so the table is
-- rebuilt in place; android and ios tokens become mobile.
CREATE TABLE device_tokens_p6 (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id       TEXT    NOT NULL UNIQUE,
    user_id         INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name            TEXT    NOT NULL,
    label           TEXT    NOT NULL DEFAULT '',
    platform        TEXT    NOT NULL DEFAULT 'web'
                    CHECK (platform IN ('web', 'desktop', 'mobile', 'cli')),
    token_hash      TEXT    NOT NULL UNIQUE,
    scopes          TEXT    NOT NULL DEFAULT '',
    created_at      TEXT    NOT NULL,
    last_used_at    TEXT,
    last_ip         TEXT,
    revoked_at      TEXT,
    rotated_from_id INTEGER REFERENCES device_tokens_p6 (id) ON DELETE SET NULL
);

INSERT INTO device_tokens_p6 (id, public_id, user_id, name, label, platform,
                              token_hash, scopes, created_at, last_used_at,
                              revoked_at, rotated_from_id)
SELECT id,
       public_id,
       user_id,
       name,
       name,
       CASE WHEN platform IN ('android', 'ios') THEN 'mobile' ELSE platform END,
       token_hash,
       scopes,
       created_at,
       last_used_at,
       revoked_at,
       NULL
FROM device_tokens;

DROP TABLE device_tokens;
ALTER TABLE device_tokens_p6 RENAME TO device_tokens;
CREATE INDEX device_tokens_user_id ON device_tokens (user_id);

CREATE TABLE device_pairings (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id   TEXT    NOT NULL UNIQUE,
    code_hash   TEXT    NOT NULL,
    user_id     INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    budget_id   INTEGER NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    platform    TEXT    NOT NULL CHECK (platform IN ('web', 'desktop', 'mobile', 'cli')),
    label       TEXT    NOT NULL DEFAULT '',
    scopes      TEXT    NOT NULL,
    expires_at  TEXT    NOT NULL,
    consumed_at TEXT,
    attempts    INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT    NOT NULL
);

CREATE UNIQUE INDEX device_pairings_active
    ON device_pairings (user_id, platform)
    WHERE consumed_at IS NULL;
CREATE INDEX device_pairings_code_hash ON device_pairings (code_hash);

CREATE TABLE audit_events (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id       TEXT    NOT NULL UNIQUE,
    budget_id       INTEGER REFERENCES budgets (id) ON DELETE SET NULL,
    actor_user_id   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    device_token_id INTEGER REFERENCES device_tokens (id) ON DELETE SET NULL,
    action          TEXT    NOT NULL,
    target          TEXT    NOT NULL DEFAULT '',
    ip              TEXT    NOT NULL DEFAULT '',
    user_agent      TEXT    NOT NULL DEFAULT '',
    detail          TEXT    NOT NULL DEFAULT '{}',
    created_at      TEXT    NOT NULL
);

CREATE INDEX audit_events_budget_created ON audit_events (budget_id, created_at);
CREATE INDEX audit_events_actor_created ON audit_events (actor_user_id, created_at);

-- +goose Down
DROP INDEX audit_events_actor_created;
DROP INDEX audit_events_budget_created;
DROP TABLE audit_events;
DROP INDEX device_pairings_code_hash;
DROP INDEX device_pairings_active;
DROP TABLE device_pairings;

CREATE TABLE device_tokens_p0 (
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

INSERT INTO device_tokens_p0 (id, public_id, user_id, name, platform, token_hash,
                              scopes, created_at, last_used_at, revoked_at)
SELECT id, public_id, user_id, name, platform, token_hash, scopes, created_at,
       last_used_at, revoked_at
FROM device_tokens;

DROP TABLE device_tokens;
ALTER TABLE device_tokens_p0 RENAME TO device_tokens;
CREATE INDEX device_tokens_user_id ON device_tokens (user_id);
