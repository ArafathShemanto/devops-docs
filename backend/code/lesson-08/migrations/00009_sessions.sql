-- +goose Up
-- One row per refresh token. A login starts a family; every refresh
-- (Lesson 8) adds a row to the same family and marks the old row used.
CREATE TABLE sessions (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family     TEXT        NOT NULL,
    token_hash BYTEA       NOT NULL UNIQUE, -- SHA-256 of the token, never the token itself
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ, -- swapped for a new token (Lesson 8)
    revoked_at TIMESTAMPTZ, -- ended by logout, or because theft was seen
    user_agent TEXT        NOT NULL DEFAULT '',
    ip         TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX sessions_family_idx ON sessions (family);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- +goose Down
DROP TABLE sessions;
