-- +goose Up
-- Indexes for the product list (Lesson 15). Each one matches a way the
-- list is filtered or sorted; an index that nothing uses only slows writes.

-- pg_trgm cuts text into 3-letter pieces ("gal", "ala", "lax", ...), so a
-- GIN index can answer name ILIKE '%galaxy%'. A normal B-tree index only
-- helps when the text starts the name ('galaxy%').
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX products_name_trgm ON products USING gin (name gin_trgm_ops);

-- ?category= (PostgreSQL does not index a foreign key by itself)
CREATE INDEX products_category_id ON products (category_id);

-- Newest first, and by price. id comes last: (value, id) is unique, which
-- the cursor needs.
CREATE INDEX products_created_at_id ON products (created_at, id);
CREATE INDEX products_price_id ON products (price_paisa, id);

-- +goose Down
DROP INDEX products_price_id;
DROP INDEX products_created_at_id;
DROP INDEX products_category_id;
DROP INDEX products_name_trgm;
DROP EXTENSION pg_trgm;
