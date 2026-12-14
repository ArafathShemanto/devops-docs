-- +goose Up
-- Who changed what, and when. Rows are only ever added, never changed.
CREATE TABLE audit_logs (
    id          BIGSERIAL   PRIMARY KEY,
    actor_id    BIGINT      REFERENCES users (id) ON DELETE SET NULL, -- NULL = the system
    action      TEXT        NOT NULL, -- user.role_changed, order.status_changed, ...
    target_type TEXT        NOT NULL, -- user, order, product, ...
    target_id   BIGINT      NOT NULL,
    details     JSONB       NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_logs_target_idx ON audit_logs (target_type, target_id);

-- +goose Down
DROP TABLE audit_logs;
