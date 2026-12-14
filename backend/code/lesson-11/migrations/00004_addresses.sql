-- +goose Up
-- A customer's saved delivery addresses.
CREATE TABLE addresses (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT        NOT NULL, -- who receives the parcel
    phone      TEXT        NOT NULL,
    line       TEXT        NOT NULL, -- house, road, area
    city       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX addresses_user_id_idx ON addresses (user_id);

-- +goose Down
DROP TABLE addresses;
