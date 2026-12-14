# Backend রোডম্যাপ

Ekta khali folder theke shuru kore ekta asol e-commerce API: dokan er 4 ta role (owner, manager, staff, customer), login, permission, cart, order, payment. Shudhu backend, Go ar PostgreSQL diye, nijer PC te, Docker chara. Protita lesson 20-40 minute: ek minute er sarkotha, chokhe dekhar animation, puro code ar asol output. Browser e dekhte `roadmap.html` kholo, lesson er alada page `documentation/index.html` e. Lesson page e animation ache, tai ogulo browser ei poro.

Shob 26 ta lesson toiri: Level 1-3 e shuru, auth ar permission; Level 4 e dokan er kaj (catalog, cart, checkout, payment); Level 5 e production er moto (cache, rate limit, background job, security, metrics); Level 6 e puro dokan ek script e. Druto chaile shudhu Level 1-3 (Lesson 1-14): shuru, auth ar permission.

Protita lesson sheshe puro code: `code/lesson-01`, `code/lesson-02` ... Atke gele nijer file er sathe milao.

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 20-40 minute. Boro lagle dui din e bhag koro. Klanto din e shudhu cheat sheet. Niyom ekta i: porpor 2 din bad na.
2. Puro set e ekta i project: `shopapi` (jemon `E:\projects\shopapi`). Protita lesson ager tar opor kichu jog kore, tai krome cholo.
3. Protita lesson sheshe `git add .` ar `git commit`. Pore kichu bhangle `git diff` dekhay ki bodlecho.
4. Code nije type koro, comment shoho, copy na.
5. Age test likha nei: protita bodol er por server chalao, `curl.exe` diye request pathao, output milao.
6. Atke gele age nije 10 minute: error er prothom line, `go vet ./...`. Tarpor `code/lesson-NN` er sathe milao.
7. PowerShell e `curl` er jaygay `curl.exe`. Server chole `8095` e, thamate `Ctrl+C`.

### Age ja jana lagbe

- [ ] Go: struct, method, interface, error, slice, map, JSON tag, package ([shekho](../golang/roadmap.html))
- [ ] SQL: `CREATE TABLE`, `SELECT ... WHERE`, `JOIN`, PRIMARY KEY ar FOREIGN KEY ([shekho](../database/roadmap.html))
- [ ] HTTP ar JSON: method, path, status code, header ([shekho](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview))
- [ ] Terminal: PowerShell e command chalano, duto terminal pashapashi
- [ ] Git: `init`, `add`, `commit`, `diff` ([shekho](https://git-scm.com/book/en/v2/Getting-Started-What-is-Git%3F))

### Setup

- [ ] Go 1.27 install, `go version` e `go1.27` dekhay ([shekho](https://go.dev/doc/install))
- [ ] PostgreSQL 18 cholche: `Get-Service postgresql*` e `Running` ([shekho](https://www.postgresql.org/download/windows/))
- [ ] `psql --version` chole, ar `postgres` user er password mone ache
- [ ] `curl.exe --version` chole (Windows e age thekei ache)
- [ ] Git ar editor (VS Code e Go extension thakle bhalo)
- Redis ekhon lagbe na: Lesson 21 e cache er shomoy.

### Age kichu shikhecho?

Docs na dekhe 5 tai parle `code/lesson-02` copy kore Lesson 3 theke shuru koro.

- [ ] Khali folder theke `go mod init` kore `GET /healthz` e `{"status":"ok"}` deoa server likhte paro
- [ ] `"GET /healthz"` e `GET` likhle ar na likhle ki tofat, bolte paro
- [ ] `.env` theke setting pore, bhul thakle shob bhul eksathe dekhate paro
- [ ] `internal/` er package baire theke keno import kora jay na, bolte paro
- [ ] Handler nije setting na pore `main` theke keno pay, bolte paro

### Porishkar rakho

`go build` er banano `.exe` mocho:

```
Remove-Item *.exe
```

Port `8095` ke dhore rekheche, ar take thamao:

```
Get-NetTCPConnection -LocalPort 8095 -State Listen | Select-Object OwningProcess
Stop-Process -Id 12345
```

Database er shob table muche migration abar (shudhu dev):

```
go run ./cmd/api -reset
```

Set sheshe `shop` database ar user mocho (ferano jay na):

```
psql -U postgres -c "DROP DATABASE shop;" -c "DROP ROLE shop;"
```

### Cheat sheet

Shob command, status code ar error er chehara ek patay: [documentation/level-0/cheat-sheet.html](documentation/level-0/cheat-sheet.html)

## Level 1: Shuru: khali folder theke chalu API (Shoptaho 1)

### [ ] Lesson 1: Khali folder theke prothom API

Folder: `shopapi`

- **Keno:** Shob backend eki jaygay theke shuru: ekta khali folder, ekta `go.mod`, ar ekta server je ekta proshner uttor dey. `GET /healthz` e `{"status":"ok"}`.
- **Topic:** `go mod init shopapi`, `cmd/api/main.go`, `http.ServeMux` (`"GET /healthz"`), `http.Server` ar `ReadHeaderTimeout`, `go run ./cmd/api`, `curl.exe -i`, 404 bonam 405
- **Bhango:** root folder e `go run .`, eki port e duto server, pattern theke `GET` muche POST pathano
- **Pass:** Khali folder theke docs na dekhe `go.mod`, `cmd/api/main.go` ar `GET /healthz` baniye `curl.exe -i` e 200 pao, ar bolte paro 404 ar 405 er tofat
- **Code:** [code/lesson-01](code/lesson-01)
- **Page:** [documentation/level-1/01-first-api.html](documentation/level-1/01-first-api.html)

```
mkdir E:\projects\shopapi
cd E:\projects\shopapi
git init
go mod init shopapi
go run ./cmd/api
# arek terminal e:
curl.exe -i http://localhost:8095/healthz
```

### [ ] Lesson 2: Folder sajano ar config

Folder: `shopapi`

- **Keno:** Shob code `main.go` te rakhle dosh ta route er por kichu khuje pawa jay na. Folder bhag hoy shebhabe, jebhabe baki shob lesson cholbe; setting ashe `.env` theke.
- **Topic:** `internal/` layout, module (`handler.go` + `routes.go`, `Register`), `config.Load()` + godotenv, `.env.example` bonam `.env`, `.gitignore`, `httpx` helper, `log/slog`, server timeout
- **Bhango:** `$env:APP_ENV = "staging"` diye chalano, `go mod tidy` bhule jaoa
- **Pass:** `.env` e man bodle code na chhuye `/api/info` e bodol dekhate paro, bhul `APP_ENV` e server na chole dekhate paro, ar bolte paro `.env` keno git e jay na
- **Code:** [code/lesson-02](code/lesson-02)
- **Page:** [documentation/level-1/02-layout-config.html](documentation/level-1/02-layout-config.html)

```
go mod tidy
Copy-Item .env.example .env
go run ./cmd/api
curl.exe http://localhost:8095/api/info
```

### [ ] Lesson 3: PostgreSQL er sathe jora

Folder: `shopapi`

- **Keno:** API r ekta smriti dorkar: PostgreSQL e app er nijer user ar database, GORM diye connect, goose diye prothom table (dokan er 4 ta role).
- **Topic:** `psql` e `shop` user ar database, `DB_*` setting, GORM + pgx connect, retry bonam shathe shathe thama, goose migration (`00001_roles.sql`, `embed`), `-migrate`, `-reset`, `/readyz`
- **Bhango:** bhul password, cholar majhe `Stop-Service postgresql-x64-18`, PostgreSQL bondho rekhe chalu
- **Pass:** `psql` diye user ar database baniye app chalate paro, `goose_db_version` e ki ache dekhate paro, ar PostgreSQL bondho kore `/healthz` 200 ar `/readyz` 503 er karon bolte paro
- **Code:** [code/lesson-03](code/lesson-03)
- **Page:** [documentation/level-1/03-postgres.html](documentation/level-1/03-postgres.html)

```
psql -U postgres -c "CREATE ROLE shop LOGIN PASSWORD 'shop-dev-pass';" -c "CREATE DATABASE shop OWNER shop;"
go mod tidy
go run ./cmd/api
curl.exe http://localhost:8095/readyz
```

### [ ] Lesson 4: API r niyom

Folder: `shopapi`

- **Keno:** Client API ke bhorsha kore tokhon i, jokhon shob uttor eki niyome ashe: `/api/v1`, thik status code, ek rokom error, 422 validation, request id, JSON log, panic holeo server na pora.
- **Topic:** `/api/v1`, ek error shape, 400 bonam 422, validator tag, `Normalize`, `X-Request-ID`, JSON log, `Recover`, router er 404/405 JSON e
- **Bhango:** handler e nil map e lekha (panic), tarpor `request_id` diye log e stack khoja
- **Pass:** `echo` te 4 ta file pathiye 200, 422, 400, 400 pao ar karon bolte paro, ar ekta panic er `request_id` diye log e tar stack khuje pao
- **Code:** [code/lesson-04](code/lesson-04)
- **Page:** [documentation/level-1/04-api-rules.html](documentation/level-1/04-api-rules.html)

```
go mod tidy
go run ./cmd/api
curl.exe -i http://localhost:8095/api/v1/nope
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/echo -H "Content-Type: application/json" -d "@requests/echo-bad.json"
```

### [ ] Lesson 5: Dokan er database design

Folder: `shopapi`

- **Keno:** Code er age kagoje dokan: ki ki jinish, kar sathe kar somporko, kon niyom kokhono bhangbe na. Puro dokan er 12 ta table, 7 ta migration e.
- **Topic:** ERD, 12 ta table, 7 ta migration, taka `BIGINT` poishay, snapshot, `deleted_at`, CHECK, FOREIGN KEY, `lower(email)` UNIQUE, cascade kothay
- **Bhango:** minus dam, nei emon category, eki email dubar, prod e `-reset`
- **Pass:** 12 ta table kagoje eke protita dag er mane bolte paro, ar `psql` e CHECK, FOREIGN KEY, UNIQUE tinta i iccha kore bhenge constraint er naam porte paro
- **Code:** [code/lesson-05](code/lesson-05)
- **Page:** [documentation/level-1/05-db-design.html](documentation/level-1/05-db-design.html)

```
go run ./cmd/api -migrate
psql -U shop -d shop -c "\dt"
psql -U shop -d shop -c "\d products"
```

## Level 2: Auth: tumi ke? (Shoptaho 2)

### [ ] Lesson 6: Register: notun account

Folder: `shopapi`

- **Keno:** Login er age account. Password kokhono database e jay na, jay tar bcrypt hash; ar body te `role` pathiye keu nijeke owner banate pare na.
- **Topic:** `internal/auth` module, `POST /api/v1/auth/register`, bcrypt (cost 12, salt, 72 byte), DTO (`registerRequest`, `userResponse`), mass assignment, email UNIQUE theke 409, prothom owner seeder, log e SQL er value na (`ParameterizedQueries`)
- **Bhango:** body shoja `User` struct e pora (`register-lazy`), ek request e nijeke owner banano
- **Pass:** register kore database e hash dekhate paro, eki email e 409 pao, `"role":"owner"` pathiye 400 pao, ar bolte paro body keno `User` struct e pora hoy na
- **Code:** [code/lesson-06](code/lesson-06)
- **Page:** [documentation/level-2/06-register.html](documentation/level-2/06-register.html)

```
mkdir internal\auth
mkdir requests
go mod tidy
go run ./cmd/api
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/auth/register -H "Content-Type: application/json" -d "@requests/register-rahim.json"
psql -U shop -d shop -c "SELECT id, email, role_id, password_hash FROM users;"
```

### [ ] Lesson 7: Login: access ar refresh token

Folder: `shopapi`

- **Keno:** Protita request e password pathano chole na. Login ekbar, tarpor chhoto meyader access token (JWT, 15 minute) ar lomba meyader refresh token (7 din, database e shudhu hash).
- **Topic:** `POST /api/v1/auth/login`, JWT (golang-jwt v5, shudhu HS256), `sessions` table, refresh token er SHA-256, `RequireLogin` middleware, `GET /api/v1/auth/me`, 401 + `WWW-Authenticate`, bhul email eo eki shomoy (`dummyHash`), `JWT_SECRET`
- **Bhango:** payload e `customer` bodle `owner` lekha (401 invalid token), `ACCESS_TTL=10s` diye meyad shesh dekha
- **Pass:** login kore `$token` diye `/me` pao, token chara 401 pao, nijer token er payload pore protita field er mane bolte paro, ar payload bodlale keno 401 ashe bolte paro
- **Code:** [code/lesson-07](code/lesson-07)
- **Page:** [documentation/level-2/07-login.html](documentation/level-2/07-login.html)

```
go mod tidy
go run ./cmd/api
$r = curl.exe -s -X POST http://localhost:8095/api/v1/auth/login -H "Content-Type: application/json" -d "@requests/login-rahim.json" | ConvertFrom-Json
$token = $r.access_token
curl.exe -i http://localhost:8095/api/v1/auth/me -H "Authorization: Bearer $token"
```

### [ ] Lesson 8: Refresh, logout, churi dhora

Folder: `shopapi`

- **Keno:** Refresh token churi hole chor 7 din chalabe. Protita refresh e notun token, puronota batil: puronota abar ele bojha jay churi, puro login bondho.
- **Topic:** `POST /auth/refresh`, rotation, family, reuse detection, `SELECT ... FOR UPDATE`, `POST /auth/logout` (204), `POST /auth/logout-all`, logout er poro access token keno chole
- **Bhango:** transaction er bhitore `return ErrRefreshReused`: rollback e family batil o muche jay, chor chaliye jay
- **Pass:** refresh e notun token pao, puronota abar pathiye puro login bondho hote dekhao, logout ar logout-all chaliye psql e `revoked_at` dekhao, ar bolte paro logout er poro access token keno chole
- **Code:** [code/lesson-08](code/lesson-08)
- **Page:** [documentation/level-2/08-refresh.html](documentation/level-2/08-refresh.html)

```
$old = $refresh
$r = @{ refresh_token = $refresh } | ConvertTo-Json -Compress | curl.exe -s -X POST http://localhost:8095/api/v1/auth/refresh -H "Content-Type: application/json" -d "@-" | ConvertFrom-Json
@{ refresh_token = $old } | ConvertTo-Json -Compress | curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/auth/refresh -H "Content-Type: application/json" -d "@-"
```

### [ ] Lesson 9: Email verify ar password reset

Folder: `shopapi`

- **Keno:** Email shotti tomar kina, ar password bhule gele ki. Duto i ek-bar er token diye, database e hash hoye, meyad soho. Dev e email terminal e chhapa hoy.
- **Topic:** `one_time_tokens` table, `mail.Sender` interface (`Console`), verify, forgot (shobai ke eki 202), reset, ek `UPDATE ... RETURNING` e "ekbar", `purpose`, reset er por shob session batil
- **Bhango:** duto reset link er puronota, verify er token diye password reset
- **Pass:** terminal er email theke token niye email verify korte paro, eki token ditiyobar 400 dekhao, account ola ar account chara email e forgot er uttor miliye dekhao, ar reset er por puronno refresh token keno 401 pay bolte paro
- **Code:** [code/lesson-09](code/lesson-09)
- **Page:** [documentation/level-2/09-verify-reset.html](documentation/level-2/09-verify-reset.html)

```
mkdir internal\platform\mail
go run ./cmd/api
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/auth/verify-email/request -H "Authorization: Bearer $token"
$t = "<Terminal 1 er email theke token>"
@{ token = $t } | ConvertTo-Json -Compress | curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/auth/verify-email -H "Content-Type: application/json" -d "@-"
```

### [ ] Lesson 10: Cookie, header, CORS

Folder: `shopapi`

- **Keno:** Browser theke API dakle token kothay thakbe, onno origin er page tomar API dakte parbe kina, ar kokhon CSRF niye bhabte hoy.
- **Topic:** CORS middleware ar allowlist (`CORS_ORIGINS`), preflight (`OPTIONS`), `HttpOnly` + `SameSite=Strict` cookie te refresh token, cookie ele Origin dekha (CSRF), `COOKIE_SECURE`, Bearer header e CSRF keno nei
- **Bhango:** prod e `CORS_ORIGINS=*`: example er secret, `*`, `COOKIE_SECURE` tinta error, server chalu i hoy na
- **Pass:** allowlist er origin e preflight 204 ar ochena origin e 403 dekhao, `cookies.txt` diye refresh kore Origin chara 403 ar Origin soho 200 pao, ar bolte paro Bearer header e keno CSRF hoy na
- **Code:** [code/lesson-10](code/lesson-10)
- **Page:** [documentation/level-2/10-cookie-cors.html](documentation/level-2/10-cookie-cors.html)

```
go run ./cmd/api
curl.exe -i -X OPTIONS http://localhost:8095/api/v1/auth/me -H "Origin: http://localhost:3000" -H "Access-Control-Request-Method: GET"
curl.exe -i -c cookies.txt -X POST http://localhost:8095/api/v1/auth/login -H "Origin: http://localhost:3000" -H "Content-Type: application/json" -d "@requests/login-rahim.json"
curl.exe -i -b cookies.txt -c cookies.txt -X POST http://localhost:8095/api/v1/auth/refresh -H "Origin: http://localhost:3000"
```

## Level 3: Permission: tumi ki korte paro? (Shoptaho 3)

### [ ] Lesson 11: Role ar permission table

Folder: `shopapi`

- **Keno:** "Owner hole parbe" code e chhoriye likhle notun niyom ele dosh jayga bodlate hoy. Tar bodole permission: kon role kon kaj pare, ek jaygay lekha (`rbac.Matrix`), database e tar copy, check memory te.
- **Topic:** 14 ta permission (`thing:action`), `permissions` ar `role_permissions` table, seeder Matrix er sathe table melay (beshi thakle muche WARN), `rbac.Store`, `/me` te permissions, `-seed-demo` (shudhu dev), PowerShell `Get-Token` function
- **Bhango:** psql e manager ke hate `user:role` dewa: chalu app jane i na, porer chalu te seeder muche dey
- **Pass:** `-seed-demo` chaliye 4 role er 4 ta token pao, psql e matrix dekhao, staff ar customer er `/me` te kon permission keno ache bolte paro, ar bolte paro psql e hate dewa permission keno teke na
- **Code:** [code/lesson-11](code/lesson-11)
- **Page:** [documentation/level-3/11-rbac.html](documentation/level-3/11-rbac.html)

```
go run ./cmd/api
go run ./cmd/api -seed-demo
function Get-Token($who) { (curl.exe -s -X POST http://localhost:8095/api/v1/auth/login -H "Content-Type: application/json" -d "@requests/login-$who.json" | ConvertFrom-Json).access_token }
$staff = Get-Token staff
curl.exe -s http://localhost:8095/api/v1/auth/me -H "Authorization: Bearer $staff"
```

### [ ] Lesson 12: RequirePermission: 401 bonam 403

Folder: `shopapi`

- **Keno:** Route e ek line e niyom: `RequirePermission("category:write")`. Ke tumi jani na: 401. Jani, kintu onumoti nei: 403.
- **Topic:** `RequirePermission` middleware (bhitore `RequireLogin`), `category` module (list shobar, lekha `category:write`), `httpx.PathID`, validator e nijer tag `slug`, `{"data": [...]}` list, 409 slug, `permission denied` log
- **Bhango:** DELETE route e `canWrite` likhte bhule jawa: token chhara i je keu category muche dey (204)
- **Pass:** 4 role er token diye eki POST pathiye 401, 403, 403, 201 pao ar protitar karon bolte paro, login chhara category list pao, ar ekta route e middleware bhule gele ki hoy dekhate paro
- **Code:** [code/lesson-12](code/lesson-12)
- **Page:** [documentation/level-3/12-require-permission.html](documentation/level-3/12-require-permission.html)

```
go run ./cmd/api
$customer = Get-Token customer
$manager = Get-Token manager
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/categories -H "Authorization: Bearer $customer" -H "Content-Type: application/json" -d "@requests/category-phones.json"
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/categories -H "Authorization: Bearer $manager" -H "Content-Type: application/json" -d "@requests/category-phones.json"
```

### [ ] Lesson 13: Nijer jinish: IDOR

Folder: `shopapi`

- **Keno:** Permission thakleo onner thikana dekha jabe na. Id bodle onner data dekha (IDOR) API r shobcheye sadharon fak.
- **Topic:** `address` module, service er protita query te `WHERE id = ? AND user_id = ?`, `user_id` token theke, onner jinishe 404 (403 na), OWASP API1
- **Bhango:** `Get` e `First(&a, id)`: onno customer Rahim er phone ar basar thikana peye jay (200)
- **Pass:** duijon customer diye dekhao ekjon onnojon er thikana GET, PUT, DELETE konotai pay na (shob 404), `First(&a, id)` diye IDOR ta nije baniye thik koro, ar bolte paro ekhane 403 keno dei na
- **Code:** [code/lesson-13](code/lesson-13)
- **Page:** [documentation/level-3/13-ownership.html](documentation/level-3/13-ownership.html)

```
go run ./cmd/api
$rahim = Get-Token rahim
$customer = Get-Token customer
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/addresses -H "Authorization: Bearer $rahim" -H "Content-Type: application/json" -d "@requests/address-home.json"
curl.exe -s -w "HTTP %{http_code}\n" http://localhost:8095/api/v1/addresses/1 -H "Authorization: Bearer $customer"
```

### [ ] Lesson 14: User management ar audit log

Folder: `shopapi`

- **Keno:** Owner karo role bodlay: ek transaction e bodol, tar shob login batil, ar audit log e ke, kokhon, ki theke ki. Nijer role bodlano jay na, shesh owner ke namano jay na.
- **Topic:** `user` module (`GET /users?role=`, `PATCH /users/{id}/role`), `audit` module (`audit.Log(tx, ...)`, JSONB details, `GET /audit-logs`), owner der row `FOR UPDATE` lock, `auth.EndSessions`
- **Bhango:** nijer-role check muche owner nijeke namay: tobu 409, shesh-owner pahara atkay
- **Pass:** owner hishebe kauke manager baniye audit e row dekhao, tar puronno refresh e 401 ar puronno access token e 403 pao ar karon bolte paro, ar bolte paro owner der row keno lock kora hoy
- **Code:** [code/lesson-14](code/lesson-14)
- **Page:** [documentation/level-3/14-user-admin.html](documentation/level-3/14-user-admin.html)

```
go run ./cmd/api
$owner = Get-Token owner
$k = curl.exe -s -X POST http://localhost:8095/api/v1/auth/login -H "Content-Type: application/json" -d "@requests/login-karim.json" | ConvertFrom-Json
@{ role = "manager" } | ConvertTo-Json -Compress | curl.exe -s -w "HTTP %{http_code}\n" -X PATCH "http://localhost:8095/api/v1/users/$($k.user.id)/role" -H "Authorization: Bearer $owner" -H "Content-Type: application/json" -d "@-"
curl.exe -s http://localhost:8095/api/v1/audit-logs -H "Authorization: Bearer $owner"
```

## Level 4: Dokan er kaj (Shoptaho 4-5)

### [ ] Lesson 15: Catalog: khoja, filter, page

Folder: `shopapi`

- **Keno:** Dokan er mul pata product list: name e khoja, category ar dam e filter, sort, ar hajar product hole page bhag. Page nombor dur er page e dhir, cursor shoja shekhane jay.
- **Topic:** `product` module, `pg_trgm` GIN index ar `ILIKE`, filter (`q`, `category`, `min_price`, `max_price`, `in_stock`), sort allowlist (`sortColumns`), offset bonam cursor (`(price_paisa, id) > (?, ?)`, `next_cursor`), `EXPLAIN`, `auth.Can`, soft delete, `PATCH /stock` (`stock:write`, audit), `Slugify`, `-seed-demo` catalog
- **Bhango:** sort er allowlist tule `?sort=` shoja `ORDER BY` te: `pg_sleep(3)` chole (3 second pore 200), ar row er krom diye owner er password hash niye ha/na uttor beriye ashe
- **Pass:** dam e sort kore `next_cursor` diye shesh page porjonto jao ar dekhao `page=2` ar cursor eki row dey, bhul `sort` e 400 pao ar bolte paro allowlist chhara ki hoy, `EXPLAIN` e trigram index dekhao, ar staff er stock bodol (200) ar product banano (403) dekhao
- **Code:** [code/lesson-15](code/lesson-15)
- **Page:** [documentation/level-4/15-catalog.html](documentation/level-4/15-catalog.html)

```
go run ./cmd/api -seed-demo
go run ./cmd/api
# arek terminal e:
curl.exe -s "http://localhost:8095/api/v1/products?sort=price&per_page=4"
curl.exe -s "http://localhost:8095/api/v1/products?category=mobile-phones&in_stock=true&max_price=1500000&sort=price"
curl.exe -s -w "HTTP %{http_code}\n" "http://localhost:8095/api/v1/products?sort=password_hash"
```

### [ ] Lesson 16: Product er chobi upload

Folder: `shopapi`

- **Keno:** Chobi ashe multipart form e. Size er shima, file er asol type (nam na), nijer dewa random nam, ar emon `Store` interface jate pore local folder bodle S3 boshano jay.
- **Topic:** `storage.Store` (`Put`, `URL`, `Delete`) ar `Local`, multipart (`-F`), `Content-Length` ar `http.MaxBytesReader` (413), `http.DetectContentType` (415), random key, 8 tar shima (409, row lock), `GET /uploads/` ar `nosniff`, `Preload`, `UPLOAD_DIR` ar `UPLOAD_URL`
- **Bhango:** byte na dekhe part er `Content-Type` bishwas kora: `.jpg` namer text file 201 pay ar `image/jpeg` hoye fere
- **Pass:** asol PNG pathiye 201 pao ar tar URL browser e kholo (`curl.exe -I` e `image/png` ar `nosniff`), 3 MiB er file e 413 ar `.jpg` namer text file e 415 pao, ar bolte paro type keno nam ba header theke nii na
- **Code:** [code/lesson-16](code/lesson-16)
- **Page:** [documentation/level-4/16-upload.html](documentation/level-4/16-upload.html)

```
go run ./cmd/api
# arek terminal e:
$manager = Get-Token manager
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/products/5/images -H "Authorization: Bearer $manager" -F "image=@requests/keyboard.png"
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/products/5/images -H "Authorization: Bearer $manager" -F "image=@requests/fake.jpg"
```

### [ ] Lesson 17: Cart: rakha, bodlano, stock er check

Folder: `shopapi`

- **Keno:** Customer er bachai kora jinish. Eki product abar rakhle notun row na, quantity bare; stock er beshi chaile atkay; ar mot taka ajker dame, poishay.
- **Topic:** `cart` module (`cart:use`), `INSERT ... ON CONFLICT (user_id, product_id) DO UPDATE` ar `EXCLUDED`, `RETURNING`, transaction e age lekha pore check (rollback), 409 `only N left` bonam 422, JOIN e ajker dam, int64 poishay mot, `available`
- **Bhango:** `put` theke stock er check muche dewa: stock 3 er boi er quantity 5 hoye jay (200)
- **Pass:** eki product dubar rekhe psql e ek row e quantity 4 dekhao, stock er beshi cheye 409 `only 3 left` pao ar bolte paro cart e keno ager shonkhai thaklo, staff er 403 dekhao, ar dam bodlale cart er mot keno bodlay bolte paro
- **Code:** [code/lesson-17](code/lesson-17)
- **Page:** [documentation/level-4/17-cart.html](documentation/level-4/17-cart.html)

```
go run ./cmd/api
# arek terminal e:
$customer = Get-Token customer
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/cart/items -H "Authorization: Bearer $customer" -H "Content-Type: application/json" -d "@requests/cart-add-lego.json"
curl.exe -s -w "HTTP %{http_code}\n" -X PUT http://localhost:8095/api/v1/cart/items/11 -H "Authorization: Bearer $customer" -H "Content-Type: application/json" -d "@requests/cart-qty-5.json"
curl.exe -s -w "HTTP %{http_code}\n" http://localhost:8095/api/v1/cart -H "Authorization: Bearer $customer"
```

### [ ] Lesson 18: Checkout: transaction ar bhir

Folder: `shopapi`

- **Keno:** Shobcheye kothin jayga. 50 jon ekshathe shesh 10 ta jinish kinle thik 10 ta order, stock kokhono minus na; ar network er karone eki checkout dubar ele order ekta i.
- **Topic:** `coupon` ar `order` module, ek transaction e checkout, race-free stock (`UPDATE ... WHERE stock >= ?`), `Idempotency-Key` (nei 400, abar 200, onno body 422), shorto-shoho UPDATE e coupon khoroch, dam ar thikanar snapshot, `GET /orders` (`order:read_all` bonam nijer), `cmd/rush`
- **Bhango:** Stock age `SELECT` kore Go te check, tarpor `SET stock = ?`: rush e 10 ta teddy te 47 ta order (lost update)
- **Pass:** `cmd/rush` e stock 3 dile thik 3 ta order ar stock 0 dekhao, eki `Idempotency-Key` dubar pathiye eki order (200) ar onno body te 422 pao, dam barar poreo puronno order e puronno dam dekhao, ar bolte paro age SELECT kore pore UPDATE korle bhire ki hoy
- **Code:** [code/lesson-18](code/lesson-18)
- **Page:** [documentation/level-4/18-checkout.html](documentation/level-4/18-checkout.html)

```
go run ./cmd/api
# arek terminal e:
$rahim = Get-Token rahim
$key = [guid]::NewGuid().ToString()
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/orders -H "Authorization: Bearer $rahim" -H "Idempotency-Key: $key" -H "Content-Type: application/json" -d "@requests/checkout-eid10.json"
go run ./cmd/rush -stock 3
```

### [ ] Lesson 19: Order er dhap: state machine

Folder: `shopapi`

- **Keno:** Order `pending_payment` theke `delivered` porjonto jay, kintu jekono dhap theke jekono dhape na. Ke kon dhape nite pare setao niyom, ar eki muhurte duijon bodlale ekjon er bodol chupchap haray na.
- **Topic:** `order.Rule` (move theke permission, `system`), `PATCH /orders/{id}/status` (age 409, pore 403), `WHERE status = ?` pahara (`order changed, reload it`), `POST /orders/{id}/cancel` (stock ferot), audit `order.status_changed`, psql `pg_sleep` diye eki muhurter bodol
- **Bhango:** `Rule` er bodole shob move shudhu `order:status` e: staff taka chhara order shipped kore, tarpor abar paid (duto i 200)
- **Pass:** Staff hishebe order ke shipped theke delivered nao, `delivered` theke pechate giye 409 ar staff er refund e 403 pao, customer hishebe nijer pending order cancel kore stock ferot dekhao, ar psql er lock diye `order changed, reload it` nije ghotiye karon bolte paro
- **Code:** [code/lesson-19](code/lesson-19)
- **Page:** [documentation/level-4/19-order-status.html](documentation/level-4/19-order-status.html)

```
go run ./cmd/api
# arek terminal e:
$staff = Get-Token staff
$rahim = Get-Token rahim
curl.exe -s -w "HTTP %{http_code}\n" -X PATCH http://localhost:8095/api/v1/orders/1/status -H "Authorization: Bearer $staff" -H "Content-Type: application/json" -d "@requests/status-refunded.json"
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/orders/3/cancel -H "Authorization: Bearer $rahim"
```

### [ ] Lesson 20: Payment: gateway ar webhook

Folder: `shopapi`

- **Keno:** Taka ashe baire er gateway theke, browser er kothay na. Khoborta shottii gateway er kina (signature), taka shottii esheche ar purota kina (validate, amount), ar eki khobor dubar ele order ekbar i paid.
- **Topic:** Nijer `fakepay` (port 8096: session, Pay page, signed IPN ar retry, validate), `payment` module (`POST /orders/{id}/pay`, `POST /payments/ipn`), HMAC-SHA256 ar `hmac.Equal`, kancha bytes e signature, idempotent IPN, `needs_refund`, `PAYMENT_*` config
- **Bhango:** IPN er signature check muchleo gateway er validate jal IPN atkay (400); validate o muchle jal IPN e order paid (200)
- **Pass:** Pay page e taka diye (`repeat=2`) duto IPN er poreo psql e ekta paid payment ar audit e ekta paid row dekhao, bhul signature e 401 ar bhul amount e 400 pao, ar bolte paro signature thakar poreo gateway ke jiggesh kora keno lage
- **Code:** [code/lesson-20](code/lesson-20)
- **Page:** [documentation/level-4/20-payment.html](documentation/level-4/20-payment.html)

```
go run ./cmd/api
# arek terminal e:
go run ./cmd/fakepay
# tritiyo terminal e:
$customer = Get-Token customer
$pay = curl.exe -s -X POST http://localhost:8095/api/v1/orders/2/pay -H "Authorization: Bearer $customer" | ConvertFrom-Json
curl.exe -s -i -X POST "$($pay.payment_url)/complete?result=success&repeat=2"
```

## Level 5: Production er moto (Shoptaho 6)

### [ ] Lesson 21: Cache: age memory, tarpor Redis

Folder: `shopapi`

- **Keno:** Product list shobcheye beshi pora hoy, bodlay kom. Cache-aside: age cache, na pele database, tarpor cache e rakha. Kothin ongsho: dam bodlale puronno uttor shathe shathe batil.
- **Topic:** `Cache` interface (memory ar Redis, go-redis v9), `REDIS_URL` khali = memory, `CACHE_TTL`, key te version (`products:v1:...`) ar lekhar por `INCR products:ver`, `X-Cache` HIT/MISS/BYPASS, Redis pore gele WARN ar database, `redis-cli`
- **Bhango:** `Update` e `s.changed(ctx)` muche dewa: dam bodler poreo list e HIT ar puronno dam, 60 second porjonto
- **Pass:** Ditiyo request e `X-Cache: HIT` ar `pg_stat_user_tables` e reads na bara dekhao, dam bodler porer request ei notun dam (MISS) pao, Redis thamiye o 200 pao, ar bolte paro `s.changed(ctx)` bhule gele kotokkhon puronno dam dekhay ar keno
- **Code:** [code/lesson-21](code/lesson-21)
- **Page:** [documentation/level-5/21-cache.html](documentation/level-5/21-cache.html)

```
go run ./cmd/api
# arek terminal e:
curl.exe -s -o NUL -D - "http://localhost:8095/api/v1/products?category=toys"
curl.exe -s -o NUL -D - "http://localhost:8095/api/v1/products?category=toys"
redis-cli KEYS "products:*"
```

### [ ] Lesson 22: Rate limit: 429 ar Retry-After

Folder: `shopapi`

- **Keno:** Login e keu minute e hajar bar password chesta korle atkate hobe. Ekta key dhore gona, shima perole 429 ar `Retry-After`. Login e dui tala: address dhore ar email dhore.
- **Topic:** fixed window (token bucket kothay), `Limiter` interface (memory, ar Redis e Lua script: `INCR` + `PEXPIRE` ek dhape), protita request e address dhore 300/minute, login e address dhore 20/minute ar email dhore 5/15 minute (shofol login e reset), `TRUST_PROXY` ar `X-Forwarded-For`, limiter bhangle request jete dewa, `RATE_LIMITS=false` shudhu `cmd/rush` er jonno
- **Bhango:** Proxy chhara `TRUST_PROXY=true`: protita chestay nijer lekha `X-Forwarded-For`, 25 ta bhul login e ekta o 429 na
- **Pass:** Bhul password 5 bar diye shoshtho bar 429 ar `Retry-After` pao, tokhon thik password o keno 429 bolte paro, Redis e `rl:` key ar tar TTL dekhao, ar bolte paro proxy chhara `TRUST_PROXY=true` keno bipod
- **Code:** [code/lesson-22](code/lesson-22)
- **Page:** [documentation/level-5/22-rate-limit.html](documentation/level-5/22-rate-limit.html)

```
go run ./cmd/api
# arek terminal e:
(1..6 | ForEach-Object { curl.exe -s -o NUL -w "%{http_code} " -X POST http://localhost:8095/api/v1/auth/login -H "Content-Type: application/json" -d "@requests/login-wrong.json" }) -join ""
curl.exe -s -i -X POST http://localhost:8095/api/v1/auth/login -H "Content-Type: application/json" -d "@requests/login-wrong.json"
redis-cli KEYS "rl:*"
```

### [ ] Lesson 23: Background job: River

Folder: `shopapi`

- **Keno:** Mail server dhir ba bondho hole customer keno opekkha korbe? Kaj queue te, worker pore kore, byartho hole abar. Queue PostgreSQL ei (River), tai job lekha jay order er eki transaction e.
- **Topic:** River (`riverdatabasesql`, `rivermigrate`), `EnqueueTx` (GORM er transaction e), `send_email` worker (5 bar, protibar aro deri te), `mail.SMTP`, proti minute e `expire_unpaid_orders` (`ORDER_PAYMENT_TTL`), `RUN_WORKERS`, `Ctrl+C` te age HTTP tarpor worker thama
- **Bhango:** `queueEmail` e `EnqueueTx` er jaygay `Enqueue`: checkout 409 e rollback hoy, tobu email jay emon order er, jeta nei
- **Pass:** Checkout er pore worker er email ar `river_job` e `completed` row dekhao, stock kom thakay 409 er pore email job er shongkha na bara dekhao, mail server bondho rekhe `attempt` bara ar thik korar pore `completed` dekhao, ar `ORDER_PAYMENT_TTL=1m` e unpaid order nije cancel hoye stock fera dekhao
- **Code:** [code/lesson-23](code/lesson-23)
- **Page:** [documentation/level-5/23-jobs.html](documentation/level-5/23-jobs.html)

```
go run ./cmd/api
# arek terminal e:
$rahim = Get-Token rahim
$key = [guid]::NewGuid().ToString()
curl.exe -s -w "HTTP %{http_code}\n" -X POST http://localhost:8095/api/v1/orders -H "Authorization: Bearer $rahim" -H "Idempotency-Key: $key" -H "Content-Type: application/json" -d "@requests/checkout-home.json"
psql -U shop -d shop -c "SELECT id, kind, state, attempt, finalized_at FROM river_job ORDER BY id;"
```

### [ ] Lesson 24: Security checklist

Folder: `shopapi`

- **Keno:** OWASP API Security Top 10 (2023) dhore puro dokane ekbar ghora: doshtar protita kon lesson er code shamlay, ar ki baki. Sathe protita uttore security header, ar `govulncheck` diye Go ar library r jana durbolota khuje thik kora.
- **Topic:** `httpx.SecurityHeaders` (nosniff, `X-Frame-Options`, CSP, `Referrer-Policy`, COOP; HSTS shudhu `HSTS_ENABLED` e) shobar bairer middleware, OWASP API Top 10 theke lesson ar file er table, `govulncheck` (`Symbol Results`, trace, `exit status 3`), `go get toolchain@go1.27.5`
- **Bhango:** `go.mod` e puronno go-redis pin (`@v9.7.2`): build thik, kintu `govulncheck` GO-2025-3540 ar amader line `redisdb.go:35` dekhay; `@latest` ar `go mod tidy` te abar 0
- **Pass:** `curl.exe -I` e 5 ta security header dekhiye protita ki atkay bolte paro, OWASP API Top 10 er protitar jonno shopapi r kon code seta shamlay ar ki baki dekhate paro, ar `govulncheck` er paowa durbolota notun version diye thik kore 0 te ano
- **Code:** [code/lesson-24](code/lesson-24)
- **Page:** [documentation/level-5/24-security.html](documentation/level-5/24-security.html)

```
go run ./cmd/api
# arek terminal e:
curl.exe -s -I "http://localhost:8095/api/v1/products?per_page=1"
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go get toolchain@go1.27.5
```

### [ ] Lesson 25: Metrics, readyz, graceful shutdown

Folder: `shopapi`

- **Keno:** Production e ki hocche dekha: koto request, koto error, koto dhir, koyta order. Kon service bondho, `/readyz` bole. Ar thamar shomoy cholmaan request shesh kore tobei thama.
- **Topic:** Prometheus client_golang (`http_requests_total`, `http_request_duration_seconds`, label e `r.Pattern`, `shop_orders_created_total`, `shop_payments_total`), alada port `localhost:9095`, `server.Health` (`/readyz` e db ar redis), `SHUTDOWN_DELAY`, thamar krom: not ready → `srv.Shutdown` → worker → metrics, Redis, database
- **Bhango:** `srv.Shutdown(ctx)` er jaygay `srv.Close()`: `Ctrl+C` e cholmaan PATCH kete jay (`curl: (52) Empty reply from server`), log e `context canceled`, stock bodlay na
- **Pass:** `/metrics` e eki route er count barte dekhao ar label e path keno bose na bolte paro, Redis bondho kore `/readyz` e 503 ar kon check `down` dekhao, ar `Ctrl+C` er shomoy cholmaan PATCH 200 peye tobe server thame dekhao (`srv.Close()` e jeta kete jay)
- **Code:** [code/lesson-25](code/lesson-25)
- **Page:** [documentation/level-5/25-observability.html](documentation/level-5/25-observability.html)

```
go run ./cmd/api
# arek terminal e:
curl.exe -s -o NUL -w "%{http_code}\n" "http://localhost:8095/api/v1/products?per_page=1"
curl.exe -s http://localhost:9095/metrics | Select-String "^http_requests_total"
curl.exe -s -w "HTTP %{http_code}\n" http://localhost:8095/readyz
```

## Level 6: Shesh project (Shoptaho 7)

### [ ] Lesson 26: Puro dokan, shuru theke shesh

Folder: `shopapi`

- **Keno:** Shob ekshathe: ek script e notun customer kene ar taka dey, staff pathay, manager refund kore, owner diner report pore. Sathe handler er comment theke Swagger docs, ar version shoho ekta `.exe`, jeta Go chhara i chole.
- **Topic:** `report` module (`GET /reports/sales`, `report:read`, Dhaka r din, `paid_at` dhore, refund alada, 366 diner shima), `MAIL_OUTBOX_FILE`, `scripts/demo.ps1` (16 dhap), swag annotation ar `swag init`, `DOCS_ENABLED`, `-version` ar `-ldflags "-X main.version=1.0.0"`, `GOOS=linux` build, README ar CHANGELOG 1.0.0
- **Bhango:** Report er tarikh `time.Parse` diye pora (zone chhara, mane UTC): raat 12:30 er order ager diner report e chole jay, ar shekhane diner naam porer din
- **Pass:** `.\scripts\demo.ps1` shuru theke shesh chaliye 16 ta dhap pao ar protita dhaper status psql e (`users`, `orders`, `payments`, `audit_logs`) miliye dekhao, owner er report e refund keno alada ar din keno Dhaka r bolte paro, ar nijer banano `shopapi.exe -version` e `1.0.0` dekhao
- **Code:** [code/lesson-26](code/lesson-26)
- **Page:** [documentation/level-6/26-final.html](documentation/level-6/26-final.html)

```
go run ./cmd/api
# arek terminal e:
go run ./cmd/fakepay
# arek terminal e:
.\scripts\demo.ps1
$owner = Get-Token owner
curl.exe -s "http://localhost:8095/api/v1/reports/sales?from=2026-12-01&to=2026-12-31" -H "Authorization: Bearer $owner"
```

## Er por (dorkar hole)

Page: [documentation/er-por/er-por.html](documentation/er-por/er-por.html)

- [ ] Age test: Go roadmap er Lesson 10, tarpor shopapi r handler e test ([shekho](../golang/roadmap.html#lesson-10))
- [ ] shopapi r Docker image: Docker roadmap ([shekho](../docker/roadmap.html))
- [ ] Push korlei build: CI/CD roadmap ([shekho](../cicd/roadmap.html))
- [ ] Kubernetes e chalano: Kubernetes roadmap ([shekho](../k8s/roadmap.html))
- [ ] Database aro gobhire: index, transaction, lock (Database roadmap Level 3) ([shekho](../database/roadmap.html#level-3))

## Shob shomoy kaje lagbe

Page: [documentation/er-por/resources.html](documentation/er-por/resources.html)

- [Go standard library: net/http](https://pkg.go.dev/net/http)
- [PostgreSQL 18 documentation](https://www.postgresql.org/docs/18/)
- [GORM guides](https://gorm.io/docs/)
- [OWASP API Security Top 10 (2023)](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)
- [MDN: HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP)
- [Go by Example](https://gobyexample.com/)
