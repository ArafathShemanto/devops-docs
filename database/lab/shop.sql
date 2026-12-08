-- Practice data for the Database roadmap: a small shop.
-- Load it (again) from the database folder:
--   docker cp lab/shop.sql dblab:/shop.sql
--   docker exec dblab psql -U postgres -d shop -f /shop.sql
-- Loading it again puts the four tables back as they were.
-- Prices are whole taka.

ALTER DATABASE shop SET timezone TO 'Asia/Dhaka';
SET timezone TO 'Asia/Dhaka';

DROP TABLE IF EXISTS order_items, orders, products, customers CASCADE;

CREATE TABLE customers (
    id        serial PRIMARY KEY,
    name      text NOT NULL,
    email     text NOT NULL UNIQUE,
    city      text NOT NULL,
    joined_on date NOT NULL DEFAULT current_date
);

CREATE TABLE products (
    id       serial PRIMARY KEY,
    name     text    NOT NULL,
    category text    NOT NULL,
    price    integer NOT NULL CHECK (price >= 0),
    stock    integer NOT NULL CHECK (stock >= 0)
);

CREATE TABLE orders (
    id          serial PRIMARY KEY,
    customer_id integer     NOT NULL REFERENCES customers (id),
    ordered_at  timestamptz NOT NULL DEFAULT now(),
    status      text        NOT NULL DEFAULT 'new'
                CHECK (status IN ('new', 'paid', 'shipped', 'cancelled'))
);

CREATE TABLE order_items (
    order_id   integer NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id integer NOT NULL REFERENCES products (id),
    qty        integer NOT NULL CHECK (qty > 0),
    price      integer NOT NULL,
    PRIMARY KEY (order_id, product_id)
);

INSERT INTO customers (name, email, city, joined_on) VALUES
    ('Rahim',  'rahim@example.com',  'Dhaka',      '2026-01-10'),
    ('Karim',  'karim@example.com',  'Chattogram', '2026-02-03'),
    ('Nusrat', 'nusrat@example.com', 'Dhaka',      '2026-03-15'),
    ('Tania',  'tania@example.com',  'Sylhet',     '2026-04-22'),
    ('Arif',   'arif@example.com',   'Khulna',     '2026-05-09'),
    ('Mitu',   'mitu@example.com',   'Dhaka',      '2026-06-18'),
    ('Sabbir', 'sabbir@example.com', 'Rajshahi',   '2026-08-01'),
    ('Joya',   'joya@example.com',   'Chattogram', '2026-10-30');

INSERT INTO products (name, category, price, stock) VALUES
    ('Mouse',           'accessories',   450,  40),
    ('Keyboard',        'accessories',  1200,  25),
    ('Monitor 24 inch', 'display',     15500,   6),
    ('USB Cable',       'accessories',   250, 100),
    ('Headphone',       'audio',        1800,  15),
    ('Speaker',         'audio',        2500,   0),
    ('SSD 512GB',       'storage',      5200,  12),
    ('Pen Drive 64GB',  'storage',       650,  50),
    ('Phone Charger',   'power',         900,  30),
    ('Power Bank',      'power',        2200,  18),
    ('Laptop Stand',    'accessories',  1500,  10),
    ('Webcam',          'display',      3200,   8);

INSERT INTO orders (customer_id, ordered_at, status) VALUES
    (1, '2026-11-01 10:15', 'paid'),
    (2, '2026-11-01 13:40', 'shipped'),
    (3, '2026-11-02 09:05', 'paid'),
    (1, '2026-11-03 18:20', 'shipped'),
    (4, '2026-11-03 20:10', 'new'),
    (5, '2026-11-04 11:30', 'cancelled'),
    (6, '2026-11-05 16:45', 'paid'),
    (2, '2026-11-05 21:00', 'paid'),
    (7, '2026-11-06 08:50', 'new'),
    (3, '2026-11-06 19:25', 'shipped');

INSERT INTO order_items (order_id, product_id, qty, price) VALUES
    (1,  1, 1,   450), (1,  4, 2,  250),
    (2,  3, 1, 15500),
    (3,  2, 1,  1200), (3,  1, 1,  450),
    (4,  7, 1,  5200),
    (5,  5, 1,  1800), (5,  9, 1,  900),
    (6, 10, 1,  2200),
    (7,  8, 3,   650), (7,  4, 1,  250),
    (8, 11, 1,  1500), (8,  2, 1, 1200),
    (9,  1, 2,   450),
    (10, 10, 1, 2200), (10, 9, 2,  900);
