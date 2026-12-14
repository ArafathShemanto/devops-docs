-- +goose Up
CREATE TABLE coupons (
    id          BIGSERIAL   PRIMARY KEY,
    code        TEXT        NOT NULL UNIQUE,
    percent_off INTEGER     NOT NULL CHECK (percent_off BETWEEN 1 AND 90),
    max_uses    INTEGER     NOT NULL CHECK (max_uses > 0),
    used_count  INTEGER     NOT NULL DEFAULT 0 CHECK (used_count <= max_uses),
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id              BIGSERIAL   PRIMARY KEY,
    user_id         BIGINT      NOT NULL REFERENCES users (id),
    status          TEXT        NOT NULL DEFAULT 'pending_payment'
                    CHECK (status IN ('pending_payment', 'paid', 'processing',
                                      'shipped', 'delivered', 'cancelled', 'refunded')),
    subtotal_paisa  BIGINT      NOT NULL CHECK (subtotal_paisa >= 0),
    discount_paisa  BIGINT      NOT NULL DEFAULT 0 CHECK (discount_paisa >= 0),
    total_paisa     BIGINT      NOT NULL CHECK (total_paisa >= 0),
    coupon_id       BIGINT      REFERENCES coupons (id),
    -- A copy of the address at checkout. Editing the address later must
    -- not move an order that is already on its way.
    ship_name       TEXT        NOT NULL,
    ship_phone      TEXT        NOT NULL,
    ship_line       TEXT        NOT NULL,
    ship_city       TEXT        NOT NULL,
    -- The same checkout sent twice must make one order (Lesson 18).
    idempotency_key TEXT        NOT NULL,
    request_hash    TEXT        NOT NULL,
    paid_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, idempotency_key)
);

CREATE INDEX orders_user_id_idx ON orders (user_id, created_at DESC);

-- The name and price as they were when the order was placed: a later price
-- change must not change what the customer paid.
CREATE TABLE order_items (
    order_id         BIGINT  NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id       BIGINT  NOT NULL REFERENCES products (id),
    name_snapshot    TEXT    NOT NULL,
    unit_price_paisa BIGINT  NOT NULL CHECK (unit_price_paisa >= 0),
    quantity         INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (order_id, product_id)
);

-- +goose Down
DROP TABLE order_items;
DROP TABLE orders;
DROP TABLE coupons;
