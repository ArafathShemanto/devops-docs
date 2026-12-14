-- +goose Up
-- What each role may do. permissions lists every action ("thing:action"),
-- role_permissions says which role has which. The rows don't come from
-- here: the app's code (rbac.Matrix) is the one place that decides, and on
-- every start a seeder makes these tables match it.
CREATE TABLE permissions (
    id   SMALLSERIAL PRIMARY KEY,
    name TEXT        NOT NULL UNIQUE -- product:write, order:refund, ...
);

CREATE TABLE role_permissions (
    role_id       SMALLINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id SMALLINT NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- +goose Down
DROP TABLE role_permissions;
DROP TABLE permissions;
