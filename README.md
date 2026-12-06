# snipr

**snipr** is a URL shortener API written in Go. Create short links anonymously or with an account, manage owned links, and inspect click and traffic analytics.

## Features

- Shorten URLs anonymously or associate them with an authenticated account
- Choose a custom short code or let snipr generate one
- Manage links: list, search, update, enable or disable, and delete
- Record click details and view per-link or account-level analytics
- Authenticate with signed JWT bearer tokens
- Cache redirects and link lookups in Redis when Redis is enabled
- Explore the API through Swagger UI
- Apply configurable request rate limiting
- Shut down cleanly on `SIGINT` or `SIGTERM`

## Tech stack

| Area | Technology |
| --- | --- |
| Language | Go 1.27.3 |
| HTTP router | [chi](https://github.com/go-chi/chi) |
| Database | PostgreSQL 18 |
| PostgreSQL driver | [pgx v5](https://github.com/jackc/pgx) |
| Query generation | [sqlc](https://sqlc.dev/) |
| Migrations | [Goose](https://github.com/pressly/goose) |
| Authentication | JWT ([golang-jwt](https://github.com/golang-jwt/jwt)) |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) |
| Logging | [Zap](https://github.com/uber-go/zap) |
| Optional cache | [Redis](https://redis.io/) |
| API documentation | [Swaggo](https://github.com/swaggo/swag) |

## Project Structure

```
snipr/
├── cmd/api/            # Application entry point and server wiring
├── internal/
│   ├── auth/           # Sign-up, sign-in, and JWT handling
│   ├── users/          # User operations
│   ├── links/          # Link shortening, redirects, and management
│   ├── clicks/         # Click recording and analytics
│   ├── ratelimiter/    # Fixed-window rate limiting
│   ├── config/         # Environment-based configuration
│   ├── db/postgresql/
│   │   ├── migrations/ # Goose SQL migrations
│   │   ├── queries/    # SQL source for sqlc
│   │   └── sqlc/       # Generated database code
│   ├── db/cache/       # Redis and no-op cache clients
│   ├── httpx/          # HTTP and authentication middleware
│   └── jsonx/          # JSON and validation helpers
├── docs/               # Generated Swagger specification
├── docker-compose.yml  # PostgreSQL service
├── Makefile
└── sqlc.yaml
```

## Getting started

### Requirements

- Go 1.27.3 or later
- Docker Compose, or a local PostgreSQL 18 instance
- Redis (optional, for link caching)
- [Goose](https://github.com/pressly/goose): `go install github.com/pressly/goose/v3/cmd/goose@latest`
- [sqlc](https://sqlc.dev/): `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` (for code generation)
- [Swag](https://github.com/swaggo/swag): `go install github.com/swaggo/swag/cmd/swag@latest` (for documentation generation)
- [Air](https://github.com/air-verse/air): `go install github.com/air-verse/air@latest` (optional, for live reload)

### 1. Clone and configure

```sh
git clone https://github.com/Fuwad13/snipr.git
cd snipr
cp .env.example .env
```

Review `.env` and set a private `JWT_SECRET` before running outside local development. The API loads `.env` at startup with `godotenv`.

### 2. Start PostgreSQL

```sh
docker compose up -d
```

The Compose service creates a local `snipr` database on port `5432` with the credentials in `docker-compose.yml`.

### 3. Apply database migrations

Goose does not load `.env` itself. Export the settings or provide the database connection explicitly.

POSIX shell:

```sh
set -a
. ./.env
set +a
goose -dir "$GOOSE_MIGRATION_DIR" "$GOOSE_DRIVER" "$GOOSE_DBSTRING" up
```

PowerShell:

```powershell
Get-Content .env | ForEach-Object {
  if ($_ -match '^\s*([^#][^=]*)=(.*)$') {
    [Environment]::SetEnvironmentVariable($matches[1].Trim(), $matches[2].Trim('"'), 'Process')
  }
}
goose -dir $env:GOOSE_MIGRATION_DIR $env:GOOSE_DRIVER $env:GOOSE_DBSTRING up
```

### 4. Start the API

```sh
go run ./cmd/api
```

The server listens on `http://localhost:8080` by default. For live reload during development, run `air` after installing it.

## Configuration

The API reads these settings from the environment or `.env`:

| Variable | Purpose | Default |
| --- | --- | --- |
| `ADDR` | HTTP listen address | `:8080` |
| `ENV` | Application environment label | `dev` |
| `API_VERSION` | Version displayed in Swagger | `1.0.0` |
| `EXTERNAL_URL` | Public host displayed in Swagger | `localhost:8080` |
| `FRONTEND_URL` | Fallback allowed CORS origin | `http://localhost:8080` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed CORS origins; takes precedence over `FRONTEND_URL` | `FRONTEND_URL` value |
| `GOOSE_DBSTRING` | PostgreSQL connection string used by the API and Goose | `host=localhost port=5432 user=postgres password=postgres dbname=snipr sslmode=disable` |
| `GOOSE_DRIVER` | Goose database driver | `postgres` |
| `GOOSE_MIGRATION_DIR` | Goose migration directory | `./internal/db/postgresql/migrations` |
| `JWT_SECRET` | Secret used to sign JWTs | empty (set this) |
| `JWT_AUDIENCE` | JWT audience claim | `snipr` |
| `JWT_ISSUER` | JWT issuer claim | `snipr` |
| `JWT_EXPIRY` | JWT lifetime | `48h` |
| `RATELIMITER_ENABLED` | Enable the in-memory fixed-window rate limiter | `true` |
| `RATELIMITER_REQUESTS_PER_TIME_FRAME` | Requests allowed in each time frame | `100` |
| `RATELIMITER_TIMEFRAME` | Rate-limit window duration | `1m` |
| `REDIS_ENABLED` | Enable Redis caching | `false` |
| `REDIS_DSN` | Redis connection URL | `redis://default:pass@localhost:6379/0?protocol=3` |

## API

With the server running, open [Swagger UI](http://localhost:8080/v1/swagger/) to explore endpoint schemas.

### Authentication and account

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/v1/sign-up` | Public | Create an account and receive a JWT |
| `POST` | `/v1/sign-in` | Public | Sign in and receive a JWT |
| `GET` | `/v1/users` | JWT | List users |

### Links and analytics

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/v1/links/shorten` | Optional JWT | Shorten a URL; associate it with the account when authenticated |
| `GET` | `/v1/links` | JWT | List your links, with pagination and filters |
| `GET` | `/v1/links/{id}` | JWT | Get one of your links |
| `PATCH` | `/v1/links/{id}` | JWT | Update a link |
| `PATCH` | `/v1/links/{id}/status` | JWT | Enable or disable a link |
| `DELETE` | `/v1/links/{id}` | JWT | Delete a link |
| `GET` | `/v1/links/{id}/clicks` | JWT | List clicks for a link |
| `GET` | `/v1/links/{id}/analytics` | JWT | Get analytics for a link |
| `GET` | `/v1/analytics` | JWT | Get account-level analytics |

### Redirect and service endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/{shortCode}` | Redirect to the destination and record the click |
| `GET` | `/v1/health` | Health check |
| `GET` | `/v1/swagger/` | Swagger UI |
| `GET` | `/v1/debug/vars` | JWT-protected Go expvar runtime metrics |

### Sign up

Usernames must contain 3-30 alphanumeric characters. Emails must be valid, and passwords must contain 8-50 characters.

```sh
curl -X POST http://localhost:8080/v1/sign-up \
  -H 'Content-Type: application/json' \
  -d '{"username":"example","email":"user@example.com","password":"strong-password"}'
```

Sign-in returns the same JWT shape using the account email and password:

```sh
curl -X POST http://localhost:8080/v1/sign-in \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"strong-password"}'
```

Send the returned token as `Authorization: Bearer <token>`.

### Shorten a URL

```sh
curl -X POST http://localhost:8080/v1/links/shorten \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://example.com/some/long/path"}'
```

Include a bearer token to associate the link with your account, and optionally provide `short_code` for a custom alias:

```sh
curl -X POST http://localhost:8080/v1/links/shorten \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <token>' \
  -d '{"original_url":"https://example.com","short_code":"mylink"}'
```

`GET /v1/links` accepts these query parameters:

| Parameter | Description |
| --- | --- |
| `limit` | Maximum results (default `20`, maximum `100`) |
| `offset` | Number of results to skip (default `0`) |
| `search` | Match a short code or destination URL |
| `is_active` | Filter by active status (`true` or `false`) |

## Development

```sh
make gen-docs                         # Regenerate Swagger documentation
make gen-sql                          # Regenerate sqlc code
make migrate-create name=<name>       # Create a Goose migration
go test ./...                         # Run tests
```

## License

[Apache License 2.0](LICENSE)
