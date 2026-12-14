# Database রোডম্যাপ

PostgreSQL diye database: prothom SELECT theke table design, index, transaction, ar sheshe nijer app er database chalano. Protita lesson 15-25 minute. Browser e dekhte `roadmap.html` kholo, lesson er alada page (dhape dhape nora chobi shoho) `documentation/index.html` e.

> **Amar tier (2026-12-14, office DevOps er jonno):** protita lesson e `Amar tier` line ache. **Must** = 1-4, 17-19. **Kaj e lagle** = 5, 7-8, 13-16. **Ekhon na** = 6, 9-12, 20. Browser e `roadmap.html` e eki badge dekhabe.

Ekta i niyom: tara nei. Klanto din e shudhu `documentation/level-0/cheat-sheet.html` dekho. Shudhu SQL chaile Level 1 ar 2 (Lesson 1-12) koro.

Sob lab ek Docker container e: `dblab` (Postgres 16, port 5433), bhitore `shop` database, `lab/shop.sql` er data diye. Lesson gulo krome cholo: ek lesson er bodol porer lesson e lage.

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 15-25 minute. Klanto din e shudhu cheat sheet e chokh bulao, shetao gona hobe. Niyom ekta i: porpor 2 din bad na.
2. Age chobi, tarpor hat: lesson er page e "chokhe dekho" r chobi ta dhape dhape chalao, tarpor SQL.
3. SQL nije type koro, copy na. Banan er bhul ar tar error pora o shekhar ongsho.
4. UPDATE ba DELETE er age `BEGIN`, fol dekhe tobe `COMMIT`, noyto `ROLLBACK`.
5. Protita lesson e 3 ta kaj: banao, bhango, thik koro.
6. Pass er kaj ta na dekhe parle tobei tick dao.
7. Error dekhle age `ERROR` ar `DETAIL` er line, tarpor cheat sheet er error table. Nije 10 minute; tarpor o na hole porer lesson dhoro, pore fire esho.

### Age ja jana lagbe

- [ ] Terminal: PowerShell ba bash e command chalano, `cd` diye folder bodlano
- [ ] Docker: `docker run`, `docker exec`, volume (Docker roadmap er Lesson 1 ar 4) ([shekho](../docker/roadmap.html))
- [ ] Level 4 er jonno: kono ekta bhashay ekta function lekha (na janleo Level 1 theke 3 chole)

### Setup

- [ ] Docker chole: `docker ps` error dekhay na
- [ ] `dblab` container cholche ([shekho](https://hub.docker.com/_/postgres))
- [ ] `lab/shop.sql` diye data bhora: `\dt` e 4 ta table
- [ ] `docker exec -it dblab psql -U postgres -d shop` e `shop=#` dekha jay

```
docker run -d --name dblab -p 5433:5432 -e POSTGRES_PASSWORD=lab -e POSTGRES_DB=shop -v dblab-data:/var/lib/postgresql/data postgres:16.16-alpine3.24
# ei set er folder theke (jekhane roadmap.html ar lab/ ache):
docker cp lab/shop.sql dblab:/shop.sql
docker exec dblab psql -U postgres -d shop -f /shop.sql
docker exec -it dblab psql -U postgres -d shop
```

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 7 theke shuru koro, age Lesson 2 ar 4 er "hate koro" chaliye (reviews table lagbe).

- [ ] 500 theke 2000 takar ponno, dam beshi theke kom, prothom 3 ta: na dekhe likhte paro
- [ ] category proti ponner shongkha ar gor dam, shudhu jekhane 2 tar beshi ponno (`GROUP BY`, `HAVING`)
- [ ] `CREATE TABLE` e thik type, `NOT NULL` ar `DEFAULT` beche nite paro
- [ ] UPDATE ba DELETE keno age `BEGIN` er bhitore, ar `WHERE` bhule gele ki hoy, bolte paro
- [ ] SQL ashole kon krome chole bolte paro: FROM, WHERE, GROUP BY, HAVING, SELECT, ORDER BY, LIMIT

### Porishkar rakho

shop notun kore (data guliye gele), ei set er folder theke:

```
docker exec dblab psql -U postgres -d postgres -c "DROP DATABASE shop WITH (FORCE)" -c "CREATE DATABASE shop"
docker cp lab/shop.sql dblab:/shop.sql
docker exec dblab psql -U postgres -d shop -f /shop.sql
```

Thamao, abar chalao (data volume e thake):

```
docker stop dblab
docker start dblab
```

Sob muche felo (lab er data chirotore jabe):

```
docker rm -f dblab
docker volume rm dblab-data
```

### Cheat sheet

SQL er chena rup, psql er `\` command, chena type ar error er mane ek page e: `documentation/level-0/cheat-sheet.html`.

## Level 1: Prothom SQL (Shoptaho 1)

### [ ] Lesson 1: Database ki, keno

- **Amar tier:** **Must**
- **Keno:** Prae sob app er pechone ekta database thake: user, order, message sob shekhane. Shurute bujhe nao database ashole ki, tarpor nijer machine e ekta chaliye prothom proshno ta koro.
- **Topic:** database ar DBMS, server-client, table, row, column, SQL, PostgreSQL, `psql`, `\dt`, `SELECT * FROM`
- **Lab:** `docker exec -it dblab psql -U postgres -d shop`, tarpor `\dt`, `SELECT * FROM customers;`, sheshe `\q`.
- **Bhango:** `;` chara Enter dao: prompt `shop-#` hoy. Table er nam bhul dao: `does not exist`.
- **Pass:** Na dekhe psql e dhuke `\dt` diye table er list ar jekono table er sob row dekhate paro
- **Docs:** [PostgreSQL tutorial: concepts](https://www.postgresql.org/docs/current/tutorial-concepts.html), [psql](https://www.postgresql.org/docs/current/app-psql.html)

```
docker exec -it dblab psql -U postgres -d shop

\dt

SELECT * FROM customers;
```

### [ ] Lesson 2: Table banano: CREATE TABLE ar INSERT

- **Amar tier:** **Must**
- **Keno:** Lab er table age thekei banano. Ebar nije ekta banao: column er nam ar type dao, tarpor row dhokao. Type thik dile bhul data database nijei atkay.
- **Topic:** `CREATE TABLE`, data type (`integer`, `text`, `numeric`, `boolean`, `date`, `timestamptz`, `serial`), `NOT NULL`, `DEFAULT`, `NULL`, `INSERT INTO ... VALUES`, `\d`
- **Lab:** `reviews` table banao, `\d reviews` dekho, tinta row INSERT koro.
- **Bhango:** `stars` e `'five'` dao: `invalid input syntax for type integer`. `product_id` bad dao: `violates not-null constraint`.
- **Pass:** Nije ekta table banate paro (thik type, ekta `NOT NULL`, ekta `DEFAULT`), ar `NULL` ar `''` er farak bolte paro
- **Docs:** [Creating a new table](https://www.postgresql.org/docs/current/tutorial-table.html), [Data types](https://www.postgresql.org/docs/current/datatype.html)

```
CREATE TABLE reviews (
    id         serial PRIMARY KEY,
    product_id integer NOT NULL,
    stars      integer NOT NULL,
    comment    text,
    created_at timestamptz NOT NULL DEFAULT now()
);

\d reviews

INSERT INTO reviews (product_id, stars, comment)
VALUES (1, 5, 'Very smooth'),
       (2, 4, NULL),
       (3, 5, 'Bright screen');
```

### [ ] Lesson 3: Data pora: SELECT, WHERE, ORDER BY, LIMIT

- **Amar tier:** **Must**
- **Keno:** Database er shobcheye beshi kaj pora. Puro table na, thik jetuku dorkar: kon column, kon row, kon krome, koyta.
- **Topic:** `SELECT` column, `WHERE` (`=`, `<>`, `>`, `AND`, `OR`, `IN`, `BETWEEN`, `LIKE`, `ILIKE`, `IS NULL`), `ORDER BY ... DESC`, `LIMIT`, `AS`
- **Lab:** WHERE, ORDER BY, LIMIT, IN, ILIKE, IS NULL diye 7 ta query.
- **Bhango:** `category = "accessories"`: `column "accessories" does not exist`. `comment = NULL`: 0 ta row, tai `IS NULL`.
- **Pass:** "Dhaka r bairer kreta, nam onujayi sajano" ar "stock shesh hoye asha 3 ta ponno" na dekhe likhte paro
- **Docs:** [Querying a table](https://www.postgresql.org/docs/current/tutorial-select.html), [Pattern matching (LIKE)](https://www.postgresql.org/docs/current/functions-matching.html)

```
SELECT name, price FROM products WHERE category = 'accessories';

SELECT name, price FROM products WHERE price > 2000 ORDER BY price DESC;

SELECT name, price FROM products ORDER BY price DESC LIMIT 3;
```

### [ ] Lesson 4: Bodlano ar mochha: UPDATE, DELETE

- **Amar tier:** **Must**
- **Keno:** Data bodlay: dam bare, stock kome, bhul row muchte hoy. Ekhane ekta bhuler dam onek: WHERE bhule gele puro table bodle jay. Tai kajer sathe nirapod obhyash tao shekho.
- **Topic:** `UPDATE ... SET ... WHERE`, `DELETE FROM ... WHERE`, `RETURNING`, WHERE chara bipod, `BEGIN` / `ROLLBACK` / `COMMIT` diye nirapode chalano
- **Lab:** BEGIN er bhitore UPDATE ar RETURNING, `stars < 5` review DELETE, WHERE chara UPDATE tarpor ROLLBACK.
- **Bhango:** `DELETE FROM customers WHERE id = 1`: `violates foreign key constraint`, karon tar order ache.
- **Note:** psql e `\set AUTOCOMMIT off` dile protita kaj nij thekei transaction e thake, `COMMIT` na dewa porjonto paka na. Notun obosthay BEGIN hate lekhar obhyash tai bhalo.
- **Pass:** BEGIN diye ekta bhul UPDATE chaliye ROLLBACK kore ager obosthay firte paro, ar psql er `UPDATE n` er mane bolte paro
- **Docs:** [Updates](https://www.postgresql.org/docs/current/tutorial-update.html), [Deletions](https://www.postgresql.org/docs/current/tutorial-delete.html), [Returning data](https://www.postgresql.org/docs/current/dml-returning.html)

```
BEGIN;
UPDATE products SET price = 480 WHERE id = 1 RETURNING id, name, price;
UPDATE products SET stock = stock - 1 WHERE id = 1 RETURNING name, stock;
COMMIT;

DELETE FROM reviews WHERE stars < 5 RETURNING *;

BEGIN;
UPDATE products SET price = 0;
SELECT name, price FROM products LIMIT 3;
ROLLBACK;
```

### [ ] Lesson 5: Hishab: COUNT, SUM, AVG, GROUP BY

- **Amar tier:** Kaj e lagle
- **Keno:** "Kotojon?", "Mot koto?", "Gore koto?" ei proshno gulo i report er pran. Onek row theke ekta shongkha banano, ar dol bhag kore protita doler shongkha.
- **Topic:** `count(*)`, `sum`, `avg`, `min`, `max`, `round`, `GROUP BY`, `HAVING`, WHERE bonam HAVING, hishaber opor `ORDER BY`
- **Lab:** count, GROUP BY city, category r hishab, HAVING diye 3000 er beshi order.
- **Bhango:** GROUP BY r baire `name`: `must appear in the GROUP BY clause or be used in an aggregate function`.
- **Pass:** "Shohor onujayi kretar shongkha, shudhu jekhane 2 joner beshi" na dekhe likhte paro, ar WHERE ar HAVING er farak bolte paro
- **Docs:** [Aggregate functions (tutorial)](https://www.postgresql.org/docs/current/tutorial-agg.html), [Aggregate functions (list)](https://www.postgresql.org/docs/current/functions-aggregate.html)

```
SELECT count(*) FROM customers;

SELECT city, count(*) FROM customers GROUP BY city ORDER BY count(*) DESC;

SELECT category, count(*), sum(stock) AS total_stock, round(avg(price)) AS avg_price
FROM products
GROUP BY category
ORDER BY category;
```

### [ ] Lesson 6: Project 1: dokaner report

- **Amar tier:** Ekhon na
- **Keno:** Level 1 er sob ek jaygay. Dokaner malik koyekta proshno korche, protitar uttor ekta query. Sheshe bujhbe SQL kon krome chole, tate onek error er mane nijei dhorte parbe.
- **Topic:** Level 1 er sob: SELECT, WHERE, ORDER BY, LIMIT, GROUP BY, HAVING; SQL cholar ashol krom; `::date` diye tarikh
- **Lab:** Nicher talikar sob gulo hole tick dao.
  - [ ] 6 ta proshner query nije likhecho, uttor milche
  - [ ] Protita query ekta file e rekhecho (jemon `report.sql`), pore abar chalano jay
  - [ ] SQL cholar krom na dekhe bolte paro
  - [ ] Nijer ekta notun proshno baniye query likhecho
- **Bhango:** `WHERE worth > 20000`: `column "worth" does not exist`, karon WHERE chole SELECT er age.
- **Pass:** 6 ta proshner query na dekhe likhte paro, ar `column "worth" does not exist` keno ashe bujhate paro
- **Docs:** [SELECT (reference)](https://www.postgresql.org/docs/current/sql-select.html), [Date/time functions](https://www.postgresql.org/docs/current/functions-datetime.html)

```
SELECT status, count(*) FROM orders GROUP BY status ORDER BY count(*) DESC;

SELECT name, price, stock FROM products WHERE stock > 0 ORDER BY price DESC LIMIT 3;

SELECT city, count(*) AS customers FROM customers GROUP BY city ORDER BY customers DESC, city;
```

## Level 2: Onek table (Shoptaho 2)

### [ ] Lesson 7: Key ar niyom: PRIMARY KEY, FOREIGN KEY, CHECK

- **Amar tier:** Kaj e lagle
- **Keno:** Table eka thake na: order jane she kon kretar, item jane she kon ponner. Key diye table jora lage, ar niyom (constraint) diye database nijei bhul jora atkay, app er code bhul korleo.
- **Topic:** `PRIMARY KEY`, `FOREIGN KEY ... REFERENCES`, `UNIQUE`, `NOT NULL`, `CHECK`, `ALTER TABLE ... ADD CONSTRAINT`, `ON DELETE CASCADE` / `RESTRICT`, `\d` e constraint pora, `GENERATED ALWAYS AS IDENTITY`
- **Lab:** `\d orders` poro, reviews e FOREIGN KEY ar CHECK bosao, tinta bhanga INSERT, CASCADE dekhe ROLLBACK.
- **Bhango:** `DELETE FROM products WHERE id = 1`: bikri howa ponno mochha jay na, foreign key atkay.
- **Note:** Notun table e `serial` er bodole ajkal lekha hoy `id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY`. Kaj ekoi, tobe eta SQL standard, ar hate bhul kore id bosano atkay. Ei set e porte shohoj bole `serial`.
- **Pass:** Nije ekta table e FOREIGN KEY ar CHECK boshiye bhanga INSERT diye porikkha korte paro, ar RESTRICT ar CASCADE kothay dibe bolte paro
- **Docs:** [Constraints](https://www.postgresql.org/docs/current/ddl-constraints.html), [Foreign keys (tutorial)](https://www.postgresql.org/docs/current/tutorial-fk.html)

```
\d orders

ALTER TABLE reviews
    ADD CONSTRAINT reviews_product_fk FOREIGN KEY (product_id) REFERENCES products (id);
ALTER TABLE reviews
    ADD CONSTRAINT stars_range CHECK (stars BETWEEN 1 AND 5);

INSERT INTO reviews (product_id, stars) VALUES (99, 5);
```

### [ ] Lesson 8: JOIN: dui table pashapashi

- **Amar tier:** Kaj e lagle
- **Keno:** Order table e shudhu customer_id, nam nei. Nam ache customers e. JOIN dui table ke key miliye pashapashi bosay, tate ek query te puro chobi: ke, ki, koto.
- **Topic:** `JOIN ... ON` (INNER), `LEFT JOIN`, table alias (`orders o`), tin-char table er JOIN, JOIN er por GROUP BY, jara nei tader khoja (`IS NULL`), cross join er bipod, ambiguous column
- **Lab:** order ar nam, LEFT JOIN, jara kenini, char table er JOIN, ke koto kinche, kon ponno bikri hoyni.
- **Bhango:** `FROM customers c, orders o`: 80 row (cross join). Dui table er `id`: `column reference "id" is ambiguous`.
- **Pass:** "Protita kreta koyta order diyeche, 0 shoho" na dekhe likhte paro (LEFT JOIN ar `count(o.id)`)
- **Docs:** [Joins between tables](https://www.postgresql.org/docs/current/tutorial-join.html), [Joined tables (reference)](https://www.postgresql.org/docs/current/queries-table-expressions.html#QUERIES-JOIN)

```
SELECT o.id, c.name, o.status
FROM orders o
JOIN customers c ON c.id = o.customer_id
ORDER BY o.id;

SELECT c.name, o.id AS order_id
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
ORDER BY c.id, o.id;

SELECT c.name
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.id IS NULL;
```

### [ ] Lesson 9: Shomporko: ek-theke-onek, onek-theke-onek

- **Amar tier:** Ekhon na
- **Keno:** Table design er ashol proshno: duto jinisher shomporko kemon? Ekjon kretar onek order. Ekta order e onek ponno, ekta ponno onek order e. Shomporko chinle kothay kon key bosbe, nijei bujhbe.
- **Topic:** one-to-many (foreign key "onek" er dike), many-to-many (junction table, dui dike foreign key, composite primary key), one-to-one (`UNIQUE` foreign key), ER diagram pora
- **Lab:** `\d order_items`, order proti line, ponno proti order, `customer_profiles` baniye dubar INSERT.
- **Bhango:** Ekoi order e ekoi ponno abar: `duplicate key value violates unique constraint "order_items_pkey"`.
- **Pass:** Chhatro, course ar bhortir jonno kagoje ER diagram akte paro, ar kon table e kon key bosbe bolte paro
- **Docs:** [Foreign keys](https://www.postgresql.org/docs/current/ddl-constraints.html#DDL-CONSTRAINTS-FK), [Database design primer (Wikipedia)](https://en.wikipedia.org/wiki/Entity%E2%80%93relationship_model)

```
\d order_items

SELECT o.id, count(*) AS lines, sum(oi.qty) AS pieces
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
GROUP BY o.id
ORDER BY o.id;

SELECT p.name, count(oi.order_id) AS orders
FROM products p
LEFT JOIN order_items oi ON oi.product_id = p.id
GROUP BY p.name
ORDER BY orders DESC, p.name;
```

### [ ] Lesson 10: Normalization: ek tottho, ek jayga

- **Amar tier:** Ekhon na
- **Keno:** Ekoi tottho dui jaygay lekha thakle ekdin duto alada hoye jabei. Normalization mane protita tottho ek jaygay rakha. Nam gulo bhari (1NF, 2NF, 3NF), bhabna ta shoja.
- **Topic:** duplicate data r tin shomossa (update, insert, delete anomaly), 1NF (ek ghore ek man), 2NF ar 3NF (tottho nijer key r opor), kokhon ichchha kore nokol rakha jay (itihash, report, `JSONB`)
- **Lab:** `sales_flat` banao, ek row e shohor bodle dui shohor dekho, customers e ekoi kaj pencil e, tarpor DROP.
- **Bhango:** Ek ghore `'Mouse, USB Cable'`: `LIKE '%Mouse%'` Mouse Pad o ane.
- **Pass:** Ekta nokol-bhora table dekhe tin anomaly r udahoron dite paro, ar sheta bhenge kon kon table hobe bolte paro
- **Docs:** [Database normalization (Wikipedia)](https://en.wikipedia.org/wiki/Database_normalization), [JSON types](https://www.postgresql.org/docs/current/datatype-json.html)

```
CREATE TABLE sales_flat AS
SELECT o.id AS order_id, c.name AS customer, c.city, p.name AS product, oi.qty, oi.price
FROM orders o
JOIN customers c    ON c.id = o.customer_id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p     ON p.id = oi.product_id;

SELECT order_id, customer, city, product FROM sales_flat WHERE customer = 'Rahim';

UPDATE sales_flat SET city = 'Chattogram' WHERE order_id = 1;
SELECT DISTINCT customer, city FROM sales_flat WHERE customer = 'Rahim';
```

### [ ] Lesson 11: Subquery, CTE ar View

- **Amar tier:** Ekhon na
- **Keno:** Kichu proshner uttor dui dhape: age ekta hishab, tarpor sheta diye ashol proshno. "Gorer cheye dami ponno" bolte age gor ta lage. Subquery ar CTE dui dhap ek query te lekhe, view sheta nam diye rekhe dey.
- **Topic:** scalar subquery, `IN (SELECT ...)`, `EXISTS` / `NOT EXISTS`, CTE (`WITH ... AS`), `CREATE VIEW`, view bonam materialized view
- **Lab:** Gorer cheye dami, IN, NOT EXISTS, CTE diye boro 3 ta order, `order_totals` view.
- **Bhango:** `id = (SELECT ... onek row)`: `more than one row returned by a subquery used as an expression`, tai `IN`.
- **Pass:** "Gor order er cheye boro order gulo" CTE diye likhte paro, ar view ar materialized view er farak bolte paro
- **Docs:** [WITH queries (CTE)](https://www.postgresql.org/docs/current/queries-with.html), [Subquery expressions](https://www.postgresql.org/docs/current/functions-subquery.html), [Views](https://www.postgresql.org/docs/current/tutorial-views.html)

```
SELECT name, price
FROM products
WHERE price > (SELECT avg(price) FROM products)
ORDER BY price DESC;

SELECT name FROM customers
WHERE id IN (SELECT customer_id FROM orders WHERE status = 'shipped');

SELECT name FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
```

### [ ] Lesson 12: Project 2: JSON er order theke thikthak table

- **Amar tier:** Ekhon na
- **Keno:** Nije design koro. Onek choto app order er sob ponno ek ghore JSON hishebe rakhe. Chole, kintu "kon ponno kotobar bikri holo" ba "ei ponno muchle ki hobe" jiggesh korlei atkay. Ekhane shei rokom ekta table theke normalized design banabe ar data shoriye anbe.
- **Topic:** Level 2 er sob: design age kagoje, `CREATE TABLE` (PK, FK, CHECK), `jsonb_array_elements`, `->>` ar `::int`, `INSERT ... SELECT` diye data shorano, mot miliye jachai
- **Lab:** Nicher talikar sob gulo hole tick dao.
  - [ ] ER diagram kagoje ekecho, PK ar FK chinhito
  - [ ] `mini_order_items` nije likhecho, niyom shoho
  - [ ] JSON theke data shoriyecho, mot milche (`same` sob `t`)
  - [ ] "Kon ponno kotota bikri" query nije likhecho
  - [ ] Bhanga JSON khuje ber korar query likhecho
- **Bhango:** `product_id` 99 ola JSON: `violates foreign key constraint`. `NOT IN (SELECT id FROM products)` diye bhul gulo khojo.
- **Pass:** JSON theke normalized table e data shorate paro, mot miliye proman korte paro kichu harayni, ar bhanga JSON khuje ber korte paro
- **Docs:** [JSON functions](https://www.postgresql.org/docs/current/functions-json.html), [INSERT ... SELECT](https://www.postgresql.org/docs/current/sql-insert.html)

```
CREATE TABLE mini_orders (
    id            serial PRIMARY KEY,
    customer_name text    NOT NULL,
    items         jsonb   NOT NULL,
    total         integer NOT NULL
);
INSERT INTO mini_orders (customer_name, items, total) VALUES
 ('Rahim', '[{"product_id": 1, "qty": 1, "price": 450}, {"product_id": 4, "qty": 2, "price": 250}]', 950),
 ('Karim', '[{"product_id": 1, "qty": 2, "price": 450}]', 900),
 ('Mitu',  '[{"product_id": 7, "qty": 1, "price": 5200}, {"product_id": 8, "qty": 2, "price": 650}]', 6500);

CREATE TABLE mini_order_items (
    order_id   integer NOT NULL REFERENCES mini_orders (id) ON DELETE CASCADE,
    product_id integer NOT NULL REFERENCES products (id),
    qty        integer NOT NULL CHECK (qty > 0),
    price      integer NOT NULL,
    PRIMARY KEY (order_id, product_id)
);
```

## Level 3: Bhitore ki hoy (Shoptaho 3)

### [ ] Lesson 13: Query kivabe chole: planner, page, EXPLAIN

- **Amar tier:** Kaj e lagle
- **Keno:** Etodin query likhecho, uttor esheche. Ebar dhakna kholo: query hate peye Postgres ki ki kore, data disk e kivabe thake, ar EXPLAIN diye tar porikolpona kivabe porbe. Porer lesson er index bujhte etuku lagbe.
- **Topic:** parser, planner, executor; 8 KB page, `pg_class.relpages`, shared buffers (memory cache); `EXPLAIN`, `EXPLAIN ANALYZE`, `BUFFERS`; Seq Scan, Hash Join; cost ar rows pora; `ANALYZE` (statistics)
- **Lab:** EXPLAIN, EXPLAIN ANALYZE, `relpages`, JOIN er plan, `BUFFERS`.
- **Bhango:** `SELEC`: syntax error, planner porjonto jay na. `EXPLAIN ANALYZE DELETE` shottii muche, tai BEGIN ar ROLLBACK.
- **Pass:** Jekono query r EXPLAIN dekhe bolte paro puro table porche kina, andaji row koto, ar `EXPLAIN ANALYZE` keno DELETE e bipod
- **Docs:** [Using EXPLAIN](https://www.postgresql.org/docs/current/using-explain.html), [How a query is processed](https://www.postgresql.org/docs/current/query-path.html)

```
EXPLAIN SELECT * FROM customers WHERE city = 'Dhaka';

EXPLAIN ANALYZE SELECT * FROM customers WHERE city = 'Dhaka';

ANALYZE;
SELECT relname, relpages, reltuples
FROM pg_class
WHERE relname IN ('customers', 'products', 'orders', 'order_items')
ORDER BY relname;
```

### [ ] Lesson 14: Index: khojar shortcut

- **Amar tier:** Kaj e lagle
- **Keno:** 12 ta row e shob i druto. 2 lakh row e ekta khujte puro table porle shomoy lage, ar hajar manush eksathe khujle server hapay. Index holo khojar shortcut. Kothay dile kaje lage ar kothay shudhu bojha, ekhane duto i dekhbe.
- **Topic:** B-tree index, `CREATE INDEX`, Seq Scan bonam Index Scan, `EXPLAIN ANALYZE` diye age-pore, `generate_series` diye boro data, index er akar ar lekhar khoroch, kokhon index kaje lage na (`lower(email)`, kom bachai), expression index, composite index, foreign key column e index
- **Lab:** 2 lakh row er `users_big`, index er age-pore EXPLAIN ANALYZE, index er akar, city te okajer index.
- **Bhango:** `lower(email) = ...`: index thakteo Seq Scan. `lower(email)` er expression index dile abar index er poth.
- **Pass:** Dhir query r EXPLAIN ANALYZE dekhe Seq Scan chinte paro, thik column e index diye age-porer shomoy dekhate paro, ar duto jayga bolte paro jekhane index kaje lage na
- **Docs:** [Indexes](https://www.postgresql.org/docs/current/indexes.html), [Use The Index, Luke](https://use-the-index-luke.com/), [Indexes on expressions](https://www.postgresql.org/docs/current/indexes-expressional.html)

```
CREATE TABLE users_big AS
SELECT g AS id,
       'user' || g || '@example.com' AS email,
       (ARRAY['Dhaka', 'Chattogram', 'Sylhet', 'Khulna'])[1 + g % 4] AS city
FROM generate_series(1, 200000) AS g;
ANALYZE users_big;

EXPLAIN ANALYZE SELECT * FROM users_big WHERE email = 'user77777@example.com';

CREATE INDEX users_big_email_idx ON users_big (email);
```

### [ ] Lesson 15: Transaction: hoy sob, noy kichui na

- **Amar tier:** Kaj e lagle
- **Keno:** Taka pathano ashole dui kaj: ek account theke komano, arekta y barano. Majhkhane biddut gele? Taka udhao. Transaction bole: hoy duto i hobe, noy ektao na. Database er shobcheye boro protishruti eta i.
- **Topic:** `BEGIN` / `COMMIT` / `ROLLBACK`, ACID, error hole puro transaction batil (`current transaction is aborted`), connection kete gele, `SAVEPOINT`, WAL (write-ahead log), autocommit
- **Lab:** `accounts` banao, thikthak transfer, CHECK bhanga transfer, COMMIT chara connection kata.
- **Bhango:** Error er porer sob command: `current transaction is aborted, commands ignored until end of transaction block`.
- **Pass:** Taka pathanor transaction likhte paro, error er por ki hoy bolte paro, ar ACID er char okkhor nijer bhashay bujhate paro
- **Docs:** [Transactions (tutorial)](https://www.postgresql.org/docs/current/tutorial-transactions.html), [Write-ahead logging](https://www.postgresql.org/docs/current/wal-intro.html)

```
CREATE TABLE accounts (
    id      serial PRIMARY KEY,
    owner   text    NOT NULL,
    balance integer NOT NULL CHECK (balance >= 0)
);
INSERT INTO accounts (owner, balance) VALUES ('Rahim', 5000), ('Karim', 1000);

BEGIN;
UPDATE accounts SET balance = balance - 2000 WHERE owner = 'Rahim';
UPDATE accounts SET balance = balance + 2000 WHERE owner = 'Karim';
COMMIT;
SELECT owner, balance FROM accounts ORDER BY id;

BEGIN;
UPDATE accounts SET balance = balance + 9000 WHERE owner = 'Karim';
UPDATE accounts SET balance = balance - 9000 WHERE owner = 'Rahim';
SELECT owner, balance FROM accounts;
COMMIT;
```

### [ ] Lesson 16: Eksathe duijon: lock, isolation, deadlock

- **Amar tier:** Kaj e lagle
- **Keno:** Database e eksathe onekei lekhe. Duijon ekoi muhurte shesh jinish ta kinle ki hobe? Lock ar isolation ei dour shamlay. Na bujhle stock minus e jay, ba app okarone atke thake.
- **Topic:** lost update, row lock, `SELECT ... FOR UPDATE`, opekkha ar deadlock, isolation level (Read Committed, Repeatable Read, Serializable), MVCC: pora lekha ke atkay na, `ctid` ar `xmin`, dead tuple ar VACUUM
- **Lab:** Dui window: FOR UPDATE ar opekkha, `ctid`/`xmin`, Repeatable Read er chobi.
- **Bhango:** Ulto krome dui row dhoro: `ERROR: deadlock detected`, ekjon thame, onnojon egoy.
- **Pass:** Dui window e lost update ar FOR UPDATE dekhate paro, deadlock baniye ke keno thamlo bolte paro, ar MVCC keno pora ke atkay na bujhate paro
- **Docs:** [Explicit locking](https://www.postgresql.org/docs/current/explicit-locking.html), [Transaction isolation](https://www.postgresql.org/docs/current/transaction-iso.html), [MVCC introduction](https://www.postgresql.org/docs/current/mvcc-intro.html)

```
-- Window A
BEGIN;
SELECT name, stock FROM products WHERE id = 11 FOR UPDATE;
-- Window B
UPDATE products SET stock = stock - 1 WHERE id = 11;
-- Window A
UPDATE products SET stock = stock - 1 WHERE id = 11;
COMMIT;
-- Window B
SELECT name, stock FROM products WHERE id = 11;

SELECT ctid, xmin, name, stock FROM products WHERE id = 11;
UPDATE products SET stock = stock WHERE id = 11;
SELECT ctid, xmin, name, stock FROM products WHERE id = 11;

-- Window A
BEGIN ISOLATION LEVEL REPEATABLE READ;
SELECT stock FROM products WHERE id = 2;
-- Window B
UPDATE products SET stock = 100 WHERE id = 2;
-- Window A
SELECT stock FROM products WHERE id = 2;
COMMIT;
SELECT stock FROM products WHERE id = 2;
-- Window B
UPDATE products SET stock = 25 WHERE id = 2;
```

## Level 4: App ar chalano (Shoptaho 4)

### [ ] Lesson 17: App theke database: connection, pool, injection

- **Amar tier:** **Must**
- **Keno:** Etodin psql e hate SQL likhecho. Ashol beboharkari ashe app diye: app connect kore, query pathay, fol dekhay. Ekhane tinta jinish thik na hole bipod: connection er thikana, connection kotogulo, ar beboharkarir lekha SQL e kivabe dhoke.
- **Topic:** connection string (`postgres://user:pass@host:port/db`), connection pool ar `max_connections`, `pg_stat_activity`, SQL injection, parameter (`$1`), `PREPARE` / `EXECUTE`, driver, query builder, ORM, sqlc
- **Lab:** `max_connections`, `pg_stat_activity`, jora dewa SQL e `OR '1'='1`, `PREPARE` ar `EXECUTE`.
- **Bhango:** `'; DROP TABLE reviews; --` jora dile DROP shottii chole (pencil e, ROLLBACK). Shomadhan parameter.
- **Pass:** Nijer bhashar driver diye parameter ola query likhte paro, injection er udahoron dekhiye bujhate paro, ar replica x pool je `max_connections` er niche thakte hoy bolte paro
- **Docs:** [SQL injection (OWASP)](https://owasp.org/www-community/attacks/SQL_Injection), [Connection strings](https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING), [node-postgres: pooling](https://node-postgres.com/features/pooling), [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool)

```
SHOW max_connections;

SELECT pid, usename, application_name, state
FROM pg_stat_activity
WHERE datname = 'shop';

SELECT id, name, email FROM customers WHERE email = 'rahim@example.com';
```

### [ ] Lesson 18: Migration: schema bodlanor khata

- **Amar tier:** **Must**
- **Keno:** App boro hoy, table e notun column lage. Kintu database ekta na: tomar laptop, bondhur laptop, test server, ashol server. Hate ALTER chalale kothao bad porbei. Migration holo kromik nombor dewa SQL file ar ekta khata, jate sob jaygay ekoi bodol, ekoi krome, ekbar i chole.
- **Topic:** versioned migration file, `schema_migrations` khata, transaction er bhitore migration, chalano migration na bodlano, nirapod `ALTER TABLE` (column jog, `NOT NULL` dhape dhape), expand ar contract, `CREATE INDEX CONCURRENTLY`, tool (golang-migrate, Flyway, Prisma migrate)
- **Lab:** `schema_migrations` khata, 002 (`active`), 003 ar 004 (phone tin dhape), `CREATE INDEX CONCURRENTLY`.
- **Bhango:** 002 dubar: `column "active" of relation "products" already exists`, transaction more, COMMIT hoy ROLLBACK.
- **Pass:** Nijer app er jonno duto migration file likhe chalate paro, `NOT NULL` column tin dhape ante paro, ar chalano migration keno bodlate nei bujhate paro
- **Docs:** [ALTER TABLE](https://www.postgresql.org/docs/current/sql-altertable.html), [golang-migrate](https://github.com/golang-migrate/migrate), [Building indexes concurrently](https://www.postgresql.org/docs/current/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY)

```
CREATE TABLE schema_migrations (
    version    text PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO schema_migrations (version) VALUES ('001_create_tables');

BEGIN;
ALTER TABLE products ADD COLUMN active boolean NOT NULL DEFAULT true;
INSERT INTO schema_migrations (version) VALUES ('002_products_active');
COMMIT;

ALTER TABLE customers ADD COLUMN phone text NOT NULL;
```

### [ ] Lesson 19: User, odhikar ar backup

- **Amar tier:** **Must**
- **Keno:** Etodin sob korecho `postgres` hoye, je sob pare: table muchte, database muchte. App ke ei khomota dile ekta choto bug ba injection sob shesh korte pare. App pabe shudhu ja dorkar. Ar joto shabdhan i thako, ekdin kichu muchbei: tokhon backup, jeta age ekbar firiye dekha.
- **Topic:** `CREATE ROLE ... LOGIN`, `GRANT` / `REVOKE`, schema ar sequence er odhikar, `\du`, `SET ROLE` diye porikkha, least privilege; `pg_dump -Fc`, `pg_restore`, ekta table ferano, restore porikkha, logical bonam physical backup
- **Lab:** `\du`, `shop_app` role ar GRANT, `SET ROLE` diye char porikkha, `pg_dump`, `docker cp`, `shop_restore` e ferano.
- **Bhango:** `DELETE FROM order_items`, tarpor `pg_restore --data-only -t order_items`: 16 ta fere.
- **Pass:** App er jonno kom khomotar role baniye `SET ROLE` diye proman korte paro she ki pare na, ar dump niye notun database e firiye row gune milate paro
- **Docs:** [Database roles](https://www.postgresql.org/docs/current/user-manag.html), [GRANT](https://www.postgresql.org/docs/current/sql-grant.html), [pg_dump](https://www.postgresql.org/docs/current/app-pgdump.html), [pg_restore](https://www.postgresql.org/docs/current/app-pgrestore.html)

```
\du

CREATE ROLE shop_app LOGIN PASSWORD 'app-pass';
GRANT CONNECT ON DATABASE shop TO shop_app;
GRANT USAGE ON SCHEMA public TO shop_app;
GRANT SELECT, INSERT, UPDATE ON customers, products, orders, order_items TO shop_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO shop_app;

SET ROLE shop_app;
SELECT current_user;
SELECT count(*) FROM products;
DELETE FROM products WHERE id = 12;
SELECT count(*) FROM reviews;
CREATE TABLE junk (id integer);
RESET ROLE;
```

### [ ] Lesson 20: Project 3: nijer app er database

- **Amar tier:** Ekhon na
- **Keno:** Shesh kaj: ja shikhle, nijer ekta app e lagao. App er database khule dekho, design er durbolota khojo, migration diye thik koro, index dao, app ke kom khomotar user dao, ar backup niye firiye dekho. Prothome lab e mohora, tarpor nijer app.
- **Topic:** Puro set: `\d`, ER diagram, normalization (JSONB theke table), migration, foreign key r index, `EXPLAIN`, role ar `GRANT`, `pg_dump`/`pg_restore`, k8s e database (StatefulSet, PVC, Secret)
- **Lab:** Nicher talikar sob gulo hole tick dao.
  - [ ] Nijer app er ER diagram ekecho, durbolotar list likhecho
  - [ ] Ontoto duto migration file likhe chaliyecho, khatay ache
  - [ ] Index chara foreign key 0 ta, ba keno rekhecho jano
  - [ ] App cholche nijer user diye, je DROP ba DELETE (jekhane dorkar nei) pare na
  - [ ] Backup niye notun database e firiye row gune miliyecho
  - [ ] App k8s e cholle: database er data PVC te, connection string Secret e
- **Bhango:** Migration chara notun app: `column "sku" does not exist`. Deploy er age migration.
- **Pass:** Nijer app er database e choy dhaper sob gulo korecho, ar kauke bujhiye bolte paro kon bodol keno
- **Docs:** [k8s Lesson 7: Storage (PV, PVC)](../k8s/documentation/level-2/07-storage.html), [k8s Lesson 21: StatefulSet](../k8s/documentation/level-4/21-statefulset.html), [k8s Lesson 5: Config, Secret](../k8s/documentation/level-1/05-config.html), [CloudNativePG](https://cloudnative-pg.io/)

```
SELECT c.conrelid::regclass AS table_name, a.attname AS column_name
FROM pg_constraint c
JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
WHERE c.contype = 'f'
  AND NOT EXISTS (
      SELECT 1 FROM pg_index i
      WHERE i.indrelid = c.conrelid AND i.indkey[0] = c.conkey[1]
  )
ORDER BY 1, 2;

BEGIN;
CREATE INDEX order_items_product_id_idx ON order_items (product_id);
CREATE INDEX reviews_product_id_idx ON reviews (product_id);
INSERT INTO schema_migrations (version) VALUES ('005_fk_indexes');
COMMIT;

SELECT table_name, string_agg(privilege_type, ', ' ORDER BY privilege_type) AS privileges
FROM information_schema.role_table_grants
WHERE grantee = 'shop_app'
GROUP BY table_name
ORDER BY table_name;
```

## Er por (dorkar hole)

- [ ] Window function: protita row rekhe doler hishab (rank, cholti mot) ([shekho](https://www.postgresql.org/docs/current/tutorial-window.html))
- [ ] JSONB ar GIN index ([shekho](https://www.postgresql.org/docs/current/datatype-json.html))
- [ ] Full-text search: `tsvector`, `to_tsquery` ([shekho](https://www.postgresql.org/docs/current/textsearch-intro.html))
- [ ] Partitioning: koti row er table mash dhore bhag ([shekho](https://www.postgresql.org/docs/current/ddl-partitioning.html))
- [ ] Replication ar failover ([shekho](https://www.postgresql.org/docs/current/high-availability.html))
- [ ] PgBouncer: hajar client, olpo connection ([shekho](https://www.pgbouncer.org/))
- [ ] Kubernetes roadmap: Lesson 7 (PVC) ar 21 (StatefulSet) ([shekho](../k8s/roadmap.html))
- [ ] CloudNativePG: k8s e Postgres er operator ([shekho](https://cloudnative-pg.io/))

## Shob shomoy kaje lagbe

- [PostgreSQL tutorial](https://www.postgresql.org/docs/current/tutorial.html)
- [SQL commands](https://www.postgresql.org/docs/current/sql-commands.html)
- [PostgreSQL Exercises](https://pgexercises.com/)
- [SQLBolt](https://sqlbolt.com/)
- [Use The Index, Luke](https://use-the-index-luke.com/)
- [The Internals of PostgreSQL](https://www.interdb.jp/pg/)
