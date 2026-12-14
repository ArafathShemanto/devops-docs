# Changelog

All notable changes to this project are written here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the version
numbers follow [Semantic Versioning](https://semver.org/).

## 1.0.0 - 2026-12-14

The first release: a complete shop API.

### Added

- Server: `net/http` ServeMux under `/api/v1`, one error shape, request ids,
  JSON logs, panic recovery, CORS, `/healthz` and `/readyz`.
- Configuration from environment variables and `.env`, checked at start.
- PostgreSQL 18 with GORM and pgx; goose migrations built into the binary;
  `-migrate`, `-reset` (dev), `-seed-demo` (dev).
- Accounts: sign-up, login, rotating refresh tokens (reuse ends the whole
  login), logout, logout everywhere, email verification and password reset by
  one-time tokens, refresh cookie for browsers.
- Roles and permissions: owner, manager, staff, customer, with the matrix in
  `rbac.Matrix`; changing a user's role (owner); audit log of sensitive actions.
- Addresses per customer.
- Catalog: categories; products with search, filters, sorting, page and cursor
  paging, soft delete, stock changes; product images (JPEG, PNG, WebP, checked
  by content).
- Cart with stock checks; checkout with coupons and an `Idempotency-Key`, stock
  taken safely under concurrency (`cmd/rush` shows it).
- Order workflow with allowed moves per permission, guarded against
  concurrent changes; customers cancel unpaid orders and the stock comes back.
- Payments through a gateway: signed sessions, signed and validated IPNs,
  exactly one effect for repeated IPNs, `needs_refund` for money that comes
  for a cancelled order; `cmd/fakepay` as the gateway in development.
- Sales report: `GET /reports/sales?from=&to=` (`report:read`), days in
  Asia/Dhaka, sales and refunds apart, best sellers.
- `MAIL_OUTBOX_FILE` (dev): every email also as one JSON line in a file.
- `scripts/demo.ps1`: one order from sign-up to refund and the report.
- Swagger page at `/docs/` when `DOCS_ENABLED=true` (swag).
- Product list cache in Redis or memory (`X-Cache`), dropped on every product change.
- Rate limits (Redis or memory): 300 requests a minute per address, login 20 a
  minute per address and 5 per 15 minutes per email; 429 with `Retry-After`.
- Background jobs with River in PostgreSQL: emails sent by a worker with
  retries and queued in the same transaction as the change; unpaid orders
  cancelled after `ORDER_PAYMENT_TTL`; SMTP or console mail.
- Security headers on every answer, HSTS behind `HSTS_ENABLED`, Go toolchain
  1.27.5 (`govulncheck` clean).
- Prometheus metrics on their own port (`METRICS_ADDR`), `/readyz` checking the
  database and Redis, graceful shutdown that lets running requests finish.
- `-version`, set at build time with `-ldflags "-X main.version=..."`.
