# Snipr — URL Shortener API

A fast, self-hosted URL shortener backend written in Go. Snipr lets you shorten URLs anonymously or under a user account, track click analytics, enable/disable links, and manage everything through a clean REST API.

## Features

- **URL Shortening** — works without an account; authenticated users get full link management
- **Custom short codes** — supply your own or let the server generate a 7-character base-62 code
- **Click analytics** — records IP, user-agent, referrer, country, region, city, device type, browser, OS, and bot detection per click
- **Link management** — list, search, update, enable/disable, and delete your links
- **JWT authentication** — sign-up / sign-in returning a bearer token
- **Swagger UI** — interactive API docs at `/v1/swagger/`
- **Graceful shutdown** — handles `SIGINT` / `SIGTERM` cleanly
- **Hot reload** — [Air](https://github.com/air-verse/air) config included for development

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.27+ |
| Router | [chi](https://github.com/go-chi/chi) |
| Database | PostgreSQL 18 |
| DB driver | [pgx v5](https://github.com/jackc/pgx) (connection pool) |
| Query generation | [sqlc](https://sqlc.dev/) |
| Migrations | [Goose](https://github.com/pressly/goose) |
| Auth | JWT ([golang-jwt](https://github.com/golang-jwt/jwt)) |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Docs | [Swaggo](https://github.com/swaggo/swag) |

## Project Structure

```
snipr/
├── cmd/api/            # Application entry point (main.go, server wiring)
├── internal/
│   ├── auth/           # Sign-up, sign-in, JWT middleware
│   ├── users/          # User management
│   ├── links/          # Link shortening, resolution, CRUD, analytics
│   ├── config/         # App, DB and JWT config from environment
│   ├── db/postgresql/
│   │   ├── migrations/ # Goose SQL migrations
│   │   ├── queries/    # Raw SQL for sqlc
│   │   └── sqlc/       # Generated type-safe Go code
│   ├── httpx/          # JWT auth middleware helpers
│   └── jsonx/          # JSON read/write helpers and validation
├── docs/               # Generated Swagger spec (do not edit manually)
├── docker-compose.yml  # PostgreSQL service
├── Makefile
└── sqlc.yaml
```

## Getting Started

### Prerequisites

- Go 1.21+
- Docker (for PostgreSQL) or a local PostgreSQL instance
- [Goose](https://github.com/pressly/goose) — `go install github.com/pressly/goose/v3/cmd/goose@latest`
- [sqlc](https://sqlc.dev/) — `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- [Swag](https://github.com/swaggo/swag) — `go install github.com/swaggo/swag/cmd/swag@latest`
- [Air](https://github.com/air-verse/air) *(optional, for hot reload)* — `go install github.com/air-verse/air@latest`

### 1. Clone & configure

```bash
git clone https://github.com/Fuwad13/snipr.git
cd snipr
cp .env.example .env
# Edit .env with your settings
```

### 2. Start PostgreSQL

```bash
docker compose up -d
```

### 3. Run migrations

```bash
goose up
```

### 4. Run the server

**Standard:**
```bash
go run ./cmd/api
```

**With hot reload (Air):**
```bash
air
```

The server starts on `http://localhost:8080` by default.

## Configuration

All configuration is loaded from environment variables (or a `.env` file):

| Variable | Description | Default |
|---|---|---|
| `ADDR` | Listen address | `:8080` |
| `ENV` | Environment (`dev` / `prod`) | `dev` |
| `API_VERSION` | Version shown in Swagger | `1.0.0` |
| `FRONTEND_URL` | Allowed CORS origin | `http://localhost:3000` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated CORS origins | — |
| `EXTERNAL_URL` | Public hostname for Swagger host | `localhost:8080` |
| `GOOSE_DRIVER` | Goose DB driver | `postgres` |
| `GOOSE_DBSTRING` | Goose connection string | — |
| `GOOSE_MIGRATION_DIR` | Path to migrations | `./internal/db/postgresql/migrations` |
| `JWT_SECRET` | Secret key for signing tokens | — |
| `JWT_AUDIENCE` | JWT audience claim | `snipr` |
| `JWT_ISSUER` | JWT issuer claim | `snipr` |
| `JWT_EXPIRY` | Token lifetime | `48h` |

## API Overview

Interactive docs are available at **`/v1/swagger/`** when the server is running.

### Auth

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/v1/sign-up` | — | Register a new user, returns JWT |
| `POST` | `/v1/sign-in` | — | Authenticate, returns JWT |

### Links

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/v1/links/shorten` | Optional | Shorten a URL |
| `GET` | `/v1/links` | Required | List your links (paginated, searchable) |
| `GET` | `/v1/links/{id}` | Required | Get a single link |
| `PATCH` | `/v1/links/{id}` | Required | Update destination URL or active status |
| `PATCH` | `/v1/links/{id}/status` | Required | Enable or disable a link |
| `DELETE` | `/v1/links/{id}` | Required | Delete a link |

### Redirect

| Method | Path | Description |
|---|---|---|
| `GET` | `/{shortCode}` | Resolve short code and redirect to original URL |

#### Shorten a link (example)

```bash
curl -X POST http://localhost:8080/v1/links/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://example.com/some/long/path"}'
```

Provide `short_code` to use a custom alias:

```bash
curl -X POST http://localhost:8080/v1/links/shorten \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"original_url": "https://example.com", "short_code": "mylink"}'
```

### Query parameters for `GET /v1/links`

| Parameter | Type | Description |
|---|---|---|
| `limit` | integer | Max results (default 20, max 100) |
| `offset` | integer | Pagination offset (default 0) |
| `search` | string | Filter by short code or original URL |
| `is_active` | boolean | Filter by active status |

## Development

### Generate Swagger docs

```bash
make gen-docs
```

### Create a new migration

```bash
make migrate-create name=<migration_name>
```

### Regenerate sqlc code

```bash
make gen-sql
```

### Run tests

```bash
go test ./...
```

## License

[Apache 2.0](LICENSE)
