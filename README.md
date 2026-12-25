# snipr

A URL shortener API written in Go. Create short links anonymously or with an account, manage your links, and view click analytics.

**Live API:** https://api.snipr.top · [Swagger UI](https://api.snipr.top/v1/swagger/)

## Features

- Shorten URLs anonymously or under an account, with an optional custom short code
- List, search, update, enable/disable, and delete your links
- Per-link and account-level click analytics
- JWT authentication
- Optional Redis cache for redirect lookups
- Per-IP rate limiting

## Tech stack

Go · [chi](https://github.com/go-chi/chi) · PostgreSQL 18 ([pgx](https://github.com/jackc/pgx)) · [sqlc](https://sqlc.dev/) · [Goose](https://github.com/pressly/goose) · Redis (optional) · [Zap](https://github.com/uber-go/zap) · [Swaggo](https://github.com/swaggo/swag)

## Project structure

```
cmd/api/                    Entry point, router and server setup
internal/
  auth/ users/ links/ clicks/   Feature packages (handler → service → repository)
  config/                   Environment-based configuration
  db/postgresql/
    migrations/             Goose SQL migrations (also the sqlc schema)
    queries/                SQL queries for sqlc
    sqlc/                   Generated code — do not edit
  db/cache/                 Redis and no-op cache clients
  httpx/                    Auth and rate-limit middleware
  jsonx/                    JSON read/write and validation helpers
  ratelimiter/              Fixed-window rate limiter
docs/                       Generated Swagger spec — do not edit
```

## Getting started

### Prerequisites

- Go 1.27+
- Docker (for PostgreSQL), or a local PostgreSQL 18
- [Goose](https://github.com/pressly/goose) v3.24+: `go install github.com/pressly/goose/v3/cmd/goose@latest`

Needed only when you change SQL, API docs, or want live reload:

- [sqlc](https://sqlc.dev/): `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- [swag](https://github.com/swaggo/swag): `go install github.com/swaggo/swag/cmd/swag@latest`
- [Air](https://github.com/air-verse/air): `go install github.com/air-verse/air@latest`

### Run locally

```sh
git clone https://github.com/Fuwad13/snipr.git
cd snipr
cp .env.example .env        # then set JWT_SECRET to a random value

docker compose up -d        # PostgreSQL on :5432, Redis on :6379
goose up                    # apply migrations (Goose reads GOOSE_* from .env)
go run ./cmd/api            # or `air` for live reload
```

The API listens on http://localhost:8080. Check it with `curl http://localhost:8080/v1/health` and browse the docs at http://localhost:8080/v1/swagger/.

The API exits at startup if `JWT_SECRET` is empty or PostgreSQL is unreachable.

### Redis cache (optional)

The Compose Redis uses the password from the default `REDIS_DSN`, so enabling the cache only needs `REDIS_ENABLED="true"` in `.env`. Use `docker compose up -d postgres` to skip Redis. If Redis is enabled but unreachable, the API logs a warning and runs without the cache.

## Configuration

Settings come from environment variables; a `.env` file in the working directory is loaded automatically. See [.env.example](.env.example).

| Variable | Purpose | Default |
| --- | --- | --- |
| `ADDR` | HTTP listen address | `:8080` |
| `ENV` | Environment label | `dev` |
| `API_VERSION` | Version shown in Swagger | `1.0.0` |
| `EXTERNAL_URL` | Host shown in Swagger | `localhost:8080` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins | value of `FRONTEND_URL` |
| `FRONTEND_URL` | Fallback CORS origin | `http://localhost:8080` |
| `PROXY_SECRET` | Shared secret the frontend sends in `X-Proxy-Secret`; requests carrying it have their visitor IP read from `X-Client-IP` and location from `X-Client-Country`, `X-Client-Region` and `X-Client-City`. Empty disables this | – |
| `GOOSE_DBSTRING` | PostgreSQL connection string (API and Goose) | `host=localhost port=5432 user=postgres password=postgres dbname=snipr sslmode=disable` |
| `GOOSE_DRIVER` | Goose driver | `postgres` |
| `GOOSE_MIGRATION_DIR` | Goose migrations directory | `./internal/db/postgresql/migrations` |
| `JWT_SECRET` | JWT signing secret — **required**, the API won't start without it | – |
| `JWT_AUDIENCE` / `JWT_ISSUER` | JWT claims | `snipr` |
| `JWT_EXPIRY` | Token lifetime | `48h` |
| `RATELIMITER_ENABLED` | Enable in-memory rate limiting | `true` |
| `RATELIMITER_REQUESTS_PER_TIME_FRAME` | Requests per window per IP | `100` |
| `RATELIMITER_TIMEFRAME` | Window length | `1m` |
| `REDIS_ENABLED` | Enable Redis cache | `false` |
| `REDIS_DSN` | Redis URL | `redis://default:pass@localhost:6379/0?protocol=3` |

## API

Full request/response schemas are in Swagger UI at `/v1/swagger/`. Authenticated endpoints take `Authorization: Bearer <token>`.

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/v1/sign-up` | – | Create an account, returns a JWT |
| `POST` | `/v1/sign-in` | – | Sign in with email and password, returns a JWT |
| `GET` | `/v1/users` | JWT | List users |
| `POST` | `/v1/links/shorten` | Optional | Shorten a URL (owned by you if authenticated) |
| `GET` | `/v1/links` | JWT | List your links (`limit`, `offset`, `search`, `is_active`) |
| `GET` | `/v1/links/{id}` | JWT | Get a link |
| `PATCH` | `/v1/links/{id}` | JWT | Update a link |
| `PATCH` | `/v1/links/{id}/status` | JWT | Enable or disable a link |
| `DELETE` | `/v1/links/{id}` | JWT | Delete a link |
| `GET` | `/v1/links/{id}/clicks` | JWT | List clicks for a link |
| `GET` | `/v1/links/{id}/analytics` | JWT | Analytics for a link |
| `GET` | `/v1/analytics` | JWT | Account-level analytics |
| `GET` | `/{shortCode}` | – | Redirect and record the click |
| `GET` | `/v1/health` | – | Health check |

### Example

```sh
# Sign up (username: 3–30 alphanumeric chars, password: 8–50 chars)
curl -X POST http://localhost:8080/v1/sign-up \
  -H 'Content-Type: application/json' \
  -d '{"username":"example","email":"user@example.com","password":"strong-password"}'

# Shorten a URL with a custom code (omit the header for an anonymous link,
# omit short_code to get a generated one)
curl -X POST http://localhost:8080/v1/links/shorten \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <token>' \
  -d '{"original_url":"https://example.com","short_code":"mylink"}'
```

## Development

```sh
go test ./...                       # run tests
make gen-sql                        # regenerate sqlc code after editing queries/ or migrations/
make gen-docs                       # regenerate Swagger docs after changing handler annotations
make migrate-create name=add_foo    # new Goose migration in GOOSE_MIGRATION_DIR
goose status                        # show applied migrations
goose down                          # roll back the latest migration
```

`make` targets use a POSIX shell; on Windows run them from Git Bash or WSL.

**Workflow for a schema change:** create a migration → `goose up` → add/edit queries in `internal/db/postgresql/queries/` → `make gen-sql`.

### Commits and releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `chore:` …). [release-please](https://github.com/googleapis/release-please) uses them to open release PRs and maintain [CHANGELOG.md](CHANGELOG.md).

### CI/CD

- **Audit** (push/PR to `main`): `go mod verify`, build, `go vet`, staticcheck, `go test -race`.
- **Deploy** (push to `main`): builds a static Linux binary, uploads it over SSH, restarts the `snipr` systemd service, and rolls back if `/v1/health` fails. Requires repo secrets `SSH_HOST`, `SSH_USER`, `SSH_PRIVATE_KEY_B64`, `SSH_KNOWN_HOSTS`. Migrations are **not** run by the pipeline — apply them on the server before deploying a schema change.

## License

[MIT](LICENSE)
