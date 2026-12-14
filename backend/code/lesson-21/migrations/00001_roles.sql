-- +goose Up
-- The shop's four roles. They are fixed data, so the migration adds the
-- rows too. What each role may do comes in Lesson 11.
CREATE TABLE roles (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

INSERT INTO roles (id, name) VALUES
    (1, 'owner'),
    (2, 'manager'),
    (3, 'staff'),
    (4, 'customer');

-- +goose Down
DROP TABLE roles;
