-- +goose Up
-- One row per payment try. tran_id is what we send to the gateway, and it
-- is unique, so the gateway's answer always finds exactly one row.
CREATE TABLE payments (
    id           BIGSERIAL   PRIMARY KEY,
    order_id     BIGINT      NOT NULL REFERENCES orders (id),
    tran_id      TEXT        NOT NULL UNIQUE,
    amount_paisa BIGINT      NOT NULL CHECK (amount_paisa > 0),
    status       TEXT        NOT NULL DEFAULT 'initiated'
                 CHECK (status IN ('initiated', 'paid', 'failed', 'needs_refund')),
    gateway_ref  TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payments_order_id_idx ON payments (order_id);

-- +goose Down
DROP TABLE payments;
