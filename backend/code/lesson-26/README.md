# shopapi

An e-commerce HTTP API in Go: a product catalog with images, carts, checkout
with coupons, payments through a gateway, an order workflow for staff, an audit
log and a sales report. Four roles (owner, manager, staff, customer) decide who
may do what.

Go 1.27, `net/http` (ServeMux), PostgreSQL 18 through GORM and pgx, goose
migrations, JWT access tokens with rotating refresh tokens, bcrypt, JSON logs
with `slog`. Redis (optional) for the product list cache and the rate limits,
River for background jobs (emails, cancelling unpaid orders), Prometheus metrics,
Swagger docs made by swag.

## Run it

You need Go 1.27 or newer and PostgreSQL 18 on `localhost:5432` with a user
`shop` that owns a database `shop`:

```powershell
psql -U postgres -c "CREATE USER shop WITH PASSWORD 'shop-dev-pass';" -c "CREATE DATABASE shop OWNER shop;"
```

Then, from this folder:

```powershell
Copy-Item .env.example .env    # then change the secrets in .env
go run ./cmd/api -seed-demo    # migrations, demo accounts and a demo catalog, then exit
go run ./cmd/api               # Terminal 1: the API on http://localhost:8095
go run ./cmd/fakepay           # Terminal 2: the test payment gateway on http://localhost:8096
.\scripts\demo.ps1             # Terminal 3: one customer's order, end to end
```

`demo.ps1` signs up a customer, verifies the email (it reads the link from
`MAIL_OUTBOX_FILE`), buys, pays through fakepay, lets staff ship the order and a
manager refund it, and prints the owner's sales report, one line per step.

Flags of `cmd/api`:

| flag | what it does |
|---|---|
| (none) | apply new migrations (if `AUTO_MIGRATE`) and serve |
| `-migrate` | apply migrations, then exit |
| `-reset` | dev only: drop every table, migrate again, then exit |
| `-seed-demo` | dev only: add `manager@`, `staff@`, `customer@shop.test` and a demo catalog, then exit |
| `-version` | print the version, then exit |

Other commands: `go run ./cmd/fakepay` (the payment gateway for development)
and `go run ./cmd/rush` (50 customers try to buy the last 10 items at the same
moment; `-buyers`, `-stock`, `-product`; start the API with `RATE_LIMITS=false`
for it, since 50 logins from one address hit the login limit).

## Build a release

```powershell
# Windows
go build -trimpath -ldflags "-s -w -X main.version=1.0.0" -o shopapi.exe ./cmd/api

# Linux (from Windows): set the target, build, then clear it again
$env:GOOS = "linux"; $env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w -X main.version=1.0.0" -o shopapi ./cmd/api
Remove-Item Env:GOOS, Env:GOARCH
```

`-X main.version=1.0.0` sets the version that `-version` prints and the start
log line shows (`dev` without it). `-s -w` leave out debug symbols (a smaller
file); `-trimpath` leaves your folder names out of the binary. The binary needs
no Go and no other files: the migrations, the Swagger page and the time zone
data are inside it. Next to it, it needs a `.env` (or real environment variables).
`CGO_ENABLED=0` (no C compiler) is enough: every dependency is pure Go.

## Configuration

Every setting is an environment variable; a `.env` file in the working folder
fills in what the environment does not set. `.env.example` has every one with
a comment. The API checks them all at start and lists every bad one at once.

| variable | default | what it is |
|---|---|---|
| `HTTP_ADDR` | `localhost:8095` | where the API listens |
| `APP_ENV` | `dev` | `dev` or `prod`; `prod` refuses example secrets and dev-only options |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_NAME`, `DB_SSLMODE` | `localhost`, `5432`, `shop`, `shop`, `disable` | PostgreSQL |
| `DB_PASSWORD` | (required) | PostgreSQL password |
| `DB_MAX_CONNS` | `5` | connection pool size |
| `AUTO_MIGRATE` | `true` | apply new migrations on start |
| `OWNER_EMAIL`, `OWNER_PASSWORD` | | the first owner, made on start when there is none |
| `JWT_SECRET` | (required) | signs access tokens, 32+ characters |
| `ACCESS_TTL`, `REFRESH_TTL` | `15m`, `168h` | token lifetimes |
| `APP_BASE_URL` | `http://localhost:3000` | the website; links in emails point there |
| `MAIL_FROM` | `Shop <no-reply@shop.test>` | sender of every email |
| `MAIL_OUTBOX_FILE` | (empty) | dev only: every email is also written to this file as one JSON line |
| `CORS_ORIGINS` | `http://localhost:3000` | websites that may call the API from a browser, comma separated |
| `COOKIE_SECURE` | `false` | refresh cookie over HTTPS only (must be `true` in prod) |
| `DEMO_PASSWORD` | | password of the `-seed-demo` accounts |
| `UPLOAD_DIR`, `UPLOAD_URL` | `uploads`, `http://localhost:8095/uploads` | product images: the folder, and where it is served |
| `PAYMENT_GATEWAY_URL` | `http://localhost:8096` | the payment gateway (fakepay in development) |
| `PAYMENT_STORE_ID` | `shopdemo` | the shop's id at the gateway |
| `PAYMENT_SECRET` | (required) | shared with the gateway; signs messages both ways |
| `PUBLIC_API_URL` | `http://localhost:8095` | where the gateway can reach this API (the IPN) |
| `REDIS_URL` | (empty) | e.g. `redis://localhost:6379/0`; empty (or Redis down at start) = cache and rate limits in memory |
| `CACHE_TTL` | `60s` | how long a cached product list lives |
| `TRUST_PROXY` | `false` | read the caller's address from `X-Forwarded-For`; only behind a real proxy |
| `RATE_LIMITS` | `true` | `false` turns the limits off for a load test from one PC; must be `true` in prod |
| `RUN_WORKERS` | `true` | this process also runs the background jobs |
| `ORDER_PAYMENT_TTL` | `30m` | an unpaid order is cancelled after this, and its stock goes back |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` | (empty), `587` | mail server; empty `SMTP_HOST` = print emails in the terminal |
| `HSTS_ENABLED` | `false` | send `Strict-Transport-Security`; only when the API is reached over HTTPS |
| `METRICS_ADDR` | `localhost:9095` | where `GET /metrics` (Prometheus) listens; keep it inside |
| `SHUTDOWN_DELAY` | `0s` | after Ctrl+C keep serving this long with `/readyz` at 503 (behind a load balancer) |
| `DOCS_ENABLED` | `false` | serve the Swagger page at `/docs/` |

## Roles

The matrix lives in `internal/rbac` (`rbac.Matrix`); the database tables are
made to match it on every start.

| permission | owner | manager | staff | customer |
|---|:-:|:-:|:-:|:-:|
| `product:write` (add, edit products and images) | yes | yes | | |
| `product:delete` | yes | | | |
| `category:write` | yes | yes | | |
| `coupon:write` | yes | yes | | |
| `stock:write` | yes | yes | yes | |
| `order:read_all` (every customer's orders) | yes | yes | yes | |
| `order:status` (processing, shipped, delivered) | yes | yes | yes | |
| `order:refund` | yes | yes | | |
| `user:read` | yes | yes | | |
| `user:role` | yes | | | |
| `audit:read` | yes | | | |
| `report:read` | yes | yes | | |
| `cart:use` (cart and checkout) | | | | yes |
| `order:own` (pay for own orders) | | | | yes |

Sign-up always makes a customer. Demo accounts (`-seed-demo`, password
`DEMO_PASSWORD`): `manager@shop.test`, `staff@shop.test`, `customer@shop.test`.

## Endpoints

Everything is under `/api/v1` except the health checks, `/uploads/` and
`/docs/`. Send the access token as `Authorization: Bearer <token>`.

| module | method and path | who |
|---|---|---|
| health | `GET /healthz`, `GET /readyz` | anyone |
| info | `GET /info` | anyone |
| auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout` | anyone |
| | `GET /auth/me`, `POST /auth/logout-all`, `POST /auth/verify-email/request` | login |
| | `POST /auth/verify-email`, `POST /auth/password/forgot`, `POST /auth/password/reset` | anyone (with the emailed token) |
| users | `GET /users` | `user:read` |
| | `PATCH /users/{id}/role` | `user:role` |
| addresses | `GET`, `POST /addresses`; `GET`, `PUT`, `DELETE /addresses/{id}` | login, own addresses only |
| categories | `GET /categories` | anyone |
| | `POST /categories`, `PUT`, `DELETE /categories/{id}` | `category:write` |
| products | `GET /products` (search, filters, sort, page or cursor), `GET /products/{slug}` | anyone |
| | `POST /products`, `PUT /products/{id}` | `product:write` |
| | `DELETE /products/{id}` | `product:delete` |
| | `PATCH /products/{id}/stock` | `stock:write` |
| | `POST /products/{id}/images`, `DELETE /products/{id}/images/{image_id}` | `product:write` |
| uploads | `GET /uploads/...` | anyone |
| cart | `GET /cart`, `POST /cart/items`, `PUT`, `DELETE /cart/items/{id}`, `DELETE /cart` | `cart:use` |
| coupons | `GET`, `POST /coupons` | `coupon:write` |
| orders | `POST /orders` (header `Idempotency-Key`) | `cart:use` |
| | `GET /orders`, `GET /orders/{id}` | login: own orders, or all with `order:read_all` |
| | `PATCH /orders/{id}/status` | the move decides: `order:status` or `order:refund` |
| | `POST /orders/{id}/cancel` | the customer, while the order is unpaid |
| payments | `POST /orders/{id}/pay` | `order:own` |
| | `POST /payments/ipn` | the gateway (signed with `PAYMENT_SECRET`) |
| audit | `GET /audit-logs` | `audit:read` |
| reports | `GET /reports/sales?from=YYYY-MM-DD&to=YYYY-MM-DD` | `report:read` |
| docs | `GET /docs/` | anyone, only when `DOCS_ENABLED=true` |
| metrics | `GET http://localhost:9095/metrics` (its own port, `METRICS_ADDR`) | Prometheus |

`/readyz` answers 200 `{"status":"ok","checks":{"db":"ok","redis":"ok"}}`, or 503
when a check fails or the API is shutting down. Every address may send 300
requests a minute, and login is limited to 20 a minute per address and 5 tries
per 15 minutes per email: above that the answer is 429 with `Retry-After`.
`GET /products` says `X-Cache: HIT`, `MISS` or `BYPASS`.

Order statuses: `pending_payment` → `paid` (only by the gateway's IPN) →
`processing` → `shipped` → `delivered`; `pending_payment` → `cancelled`;
`paid`, `processing`, `shipped` or `delivered` → `refunded`.

The sales report counts an order on the day it was paid, in Asia/Dhaka time:
`paid`, `processing`, `shipped` and `delivered` orders are sales, `refunded`
ones are listed apart, unpaid and cancelled ones are left out.

## Conventions

- Money is a whole number of paisa (100 paisa = 1 taka); its JSON fields end in `_paisa`.
- Every error has the same shape: `{"error": "..."}`, plus `"fields"` for 422
  (one message per bad field) and `"request_id"` for 500.
- 400 = a malformed request or query, 422 = a well-formed JSON body that breaks
  a rule, 409 = the request conflicts with the current state.
- Long lists (products, orders) take `?page=` and `?per_page=` (at most 100)
  and answer `{"data": [...], "meta": {"page", "per_page", "total", "last_page"}}`;
  products also give a `next_cursor` for `?cursor=`.
- Times are RFC 3339; the database keeps `timestamptz`.

## API docs (Swagger)

With `DOCS_ENABLED=true` the API serves a Swagger page at
`http://localhost:8095/docs/`. The page is made from the `@` comments above the
handlers and above `main`. After changing one, make the spec again:

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go
```

It writes `docs/docs.go`, `docs/swagger.json` and `docs/swagger.yaml`; commit them.

## Layout

```
cmd/api          the API (main.go wires every module)
cmd/fakepay      a test payment gateway for development
cmd/rush         a load test: many buyers, few items
internal/<name>  one module each: model.go, service.go, handler.go, routes.go
internal/httpx   JSON, errors, paging, middleware shared by every module
internal/platform  database, migrations, mail, storage, cache, rate limits, jobs, metrics
migrations       SQL migrations (goose), built into the binary
scripts/demo.ps1 the whole shop, end to end
docs             the Swagger spec (made by swag init)
```

## Checks

```powershell
gofmt -l .; go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```
