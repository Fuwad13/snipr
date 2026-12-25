<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.svg">
  <img src=".github/assets/logo-light.svg" alt="" width="64">
</picture>

# snipr

**The Go API behind [snipr.top](https://snipr.top): short links that remember every click.**

[![CI](https://github.com/Fuwad13/snipr/actions/workflows/audit.yaml/badge.svg)](https://github.com/Fuwad13/snipr/actions/workflows/audit.yaml)
[![Release](https://img.shields.io/github/v/release/Fuwad13/snipr)](https://github.com/Fuwad13/snipr/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/Fuwad13/snipr)](go.mod)
[![License: MIT](https://img.shields.io/github/license/Fuwad13/snipr)](LICENSE)

[Live app](https://snipr.top) · [API docs](https://api.snipr.top/v1/swagger/) · [Quick start](#quick-start) · [Changelog](CHANGELOG.md)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/link-analytics-dark.png">
  <img src=".github/assets/link-analytics-light.png" alt="A link's page in the snipr web app, with its clicks over time" width="860">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/world-map-dark.png">
  <img src=".github/assets/world-map-light.png" alt="Clicks by country on a world map, with a ranked list beside it" width="860">
</picture>

<sub>The web app at snipr.top, with sample data</sub>

</div>

## About

snipr shortens URLs and records who clicks them. Anyone can create a short link. With an account you can edit, pause and search your links, and see where the clicks came from.

This repository is the backend: a JSON API and the redirect itself. The web app at [snipr.top](https://snipr.top) is a separate Next.js project that talks to it.

## Features

- **Short links:** generated 7-character codes or your own, with or without an account.
- **Link management:** list, search, filter, edit, pause and delete.
- **Click analytics:** per link or for the whole account, by hour, day, week or month in any time zone.
- **Breakdowns:** referrer, country, city, device, browser, OS, and weekday by hour.
- **Comparisons:** the same figures for the period before, or a chart split by source, country, device and more.
- **People and bots:** known bots are flagged and counted apart.
- **Fast redirects:** clicks are saved in the background, and Redis can cache lookups.
- **Safe defaults:** JWT sign-in, a rate limit per IP address, and reserved codes that can't be taken.

## How it works

```mermaid
flowchart LR
    V([Visitor]) --> W[snipr web app<br/>Next.js]
    C([API client]) --> A
    W --> A[snipr API<br/>Go, chi]
    A -.->|optional cache| R[(Redis)]
    A --> P[(PostgreSQL)]
```

A short link opens on the web app, which asks the API where the code goes. The API answers with a `302` and saves the click in the background, so the visitor doesn't wait for it.

Each click stores the time, IP address, user agent, referrer, place, device, browser, OS and whether it looks like a bot. The place comes from the web app, and the API trusts it only when the request carries the shared `PROXY_SECRET`.

## Quick start

You need [Go](https://go.dev/dl/) 1.27.3 or later, [Docker](https://docs.docker.com/get-docker/) and [Goose](https://github.com/pressly/goose) 3.24 or later.

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest

git clone https://github.com/Fuwad13/snipr.git
cd snipr
cp .env.example .env      # then set JWT_SECRET to a random value

docker compose up -d      # PostgreSQL and Redis
goose up                  # create the tables
go run ./cmd/api
```

The API is now on <http://localhost:8080>, and its docs are at <http://localhost:8080/v1/swagger/>.

## Usage

Shorten a URL, no account needed:

```sh
curl -X POST http://localhost:8080/v1/links/shorten \
  -H 'Content-Type: application/json' \
  -d '{"original_url": "https://go.dev/doc/effective_go", "short_code": "effective-go"}'
```

```json
{
  "id": 1,
  "short_code": "effective-go",
  "original_url": "https://go.dev/doc/effective_go",
  "is_active": true,
  "created_at": "2026-12-25T10:00:00Z",
  "updated_at": "2026-12-25T10:00:00Z"
}
```

`http://localhost:8080/effective-go` now redirects there. Links you make while signed in are yours to edit and track. Create an account, then send the token you get back with each request:

```sh
curl -X POST http://localhost:8080/v1/sign-up \
  -H 'Content-Type: application/json' \
  -d '{"username": "gopher", "email": "gopher@example.com", "password": "a-long-password"}'

curl 'http://localhost:8080/v1/analytics?bucket=week&tz=Asia/Dhaka&compare=previous' \
  -H 'Authorization: Bearer <token>'
```

## API documentation

The endpoints, their options and their responses are described in the [Swagger docs](https://api.snipr.top/v1/swagger/). When you run the API yourself, they are at `/v1/swagger/`, and the OpenAPI file is [docs/swagger.yaml](docs/swagger.yaml).

## Configuration

Settings are environment variables, and a `.env` file is loaded if there is one. Only `JWT_SECRET` is required.

| Variable | What it sets | Default |
| --- | --- | --- |
| `JWT_SECRET` | Key that signs tokens. **Required** | |
| `JWT_EXPIRY` | How long a token lasts | `48h` |
| `GOOSE_DBSTRING` | PostgreSQL connection, for the API and Goose | The Compose database |
| `CORS_ALLOWED_ORIGINS` | Origins that may call the API from a browser, separated by commas | `FRONTEND_URL` |
| `PROXY_SECRET` | Secret shared with the web app, so it can pass on the visitor's IP address and place | Off |
| `REDIS_ENABLED` | Cache redirect lookups in Redis | `false` |
| `REDIS_DSN` | Redis connection | The Compose Redis |

<details>
<summary>All other settings</summary>

| Variable | What it sets | Default |
| --- | --- | --- |
| `ADDR` | Address the server listens on | `:8080` |
| `ENV` | Environment name used in logs | `dev` |
| `FRONTEND_URL` | Allowed origin when `CORS_ALLOWED_ORIGINS` is not set | `http://localhost:8080` |
| `EXTERNAL_URL` | Host shown in the Swagger docs | `localhost:8080` |
| `API_VERSION` | Version shown in the Swagger docs | `1.0.0` |
| `JWT_AUDIENCE`, `JWT_ISSUER` | Token claims | `snipr` |
| `RATELIMITER_ENABLED` | Limit requests per IP address | `true` |
| `RATELIMITER_REQUESTS_PER_TIME_FRAME` | Requests allowed in each window | `100` |
| `RATELIMITER_TIMEFRAME` | Length of the window | `1m` |
| `GOOSE_DRIVER` | Goose database driver | `postgres` |
| `GOOSE_MIGRATION_DIR` | Folder with the migrations | `./internal/db/postgresql/migrations` |

</details>

If Redis is enabled but can't be reached, the API logs a warning and runs without the cache.

## Project structure

```
cmd/api/              entry point, routes and server setup
internal/
  auth/               sign-up, sign-in and tokens
  links/              short links and the redirect
  clicks/             click recording and analytics
  users/              user queries (no public routes)
  httpx/              auth, rate limit and client IP middleware
  db/postgresql/      migrations, SQL queries and generated sqlc code
  db/cache/           Redis client, and a no-op one when it's off
  config/ jsonx/ ratelimiter/
docs/                 generated Swagger spec
```

Each feature package has the same layers: handler, service, repository. The code in `docs/` and `internal/db/postgresql/sqlc/` is generated, so change the annotations or the SQL instead.

## Development

```sh
go test ./...                     # run the tests
air                               # run with live reload
make migrate-create name=add_foo  # new migration, then `goose up`
make gen-sql                      # after changing a query or a migration
make gen-docs                     # after changing a handler's annotations
```

These use [Air](https://github.com/air-verse/air), [sqlc](https://sqlc.dev/) and [swag](https://github.com/swaggo/swag). On Windows, run `make` from Git Bash or WSL.

Every push to `main` is tested and then deployed. Migrations are not part of the deploy, so apply them first.

## Contributing

Issues and pull requests are welcome. Before you open one, run `go vet ./...`, `staticcheck ./...` and `go test -race ./...`, which are the checks CI runs. Commits follow [Conventional Commits](https://www.conventionalcommits.org/), and [release-please](https://github.com/googleapis/release-please) turns them into releases and the changelog.

## License

[MIT](LICENSE)
