-- +goose Up
-- Everyone who logs in: customers and the shop's own people. role_id says
-- which of the four roles they have.
CREATE TABLE users (
    id                BIGSERIAL   PRIMARY KEY,
    name              TEXT        NOT NULL,
    email             TEXT        NOT NULL,
    password_hash     TEXT        NOT NULL,
    role_id           SMALLINT    NOT NULL REFERENCES roles (id),
    email_verified_at TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One account per email, whatever the letter case: Rahim@x.com = rahim@x.com.
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- +goose Down
DROP TABLE users;
