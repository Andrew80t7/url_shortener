# URL Shortener

A compact URL-shortening service written in Go. It creates generated or custom short links,
redirects through a Redis cache-aside layer, persists data in PostgreSQL, and records click
analytics. Analytics failures never prevent a successful redirect.

## Architecture and stack

HTTP handlers call application services, which use PostgreSQL repositories and an optional
Redis cache. PostgreSQL remains the source of truth; Redis only accelerates redirect lookups.

- Go 1.24, standard `net/http`
- PostgreSQL 15 with `pgx`
- Redis 7
- `golang-migrate`, Docker, Docker Compose

## Repository structure

```text
cmd/server/          application entry point and graceful shutdown
internal/cache/      Redis cache-aside adapter
internal/config/     environment configuration
internal/database/   PostgreSQL connection setup
internal/httpapi/    HTTP routing and handlers
internal/model/      domain models
internal/repository/ PostgreSQL repositories and integration tests
internal/service/    application logic
internal/shortkey/   cryptographic base62 key generation
migrations/          versioned PostgreSQL migrations
```

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8000` | HTTP port |
| `DATABASE_URL` | local PostgreSQL URL | PostgreSQL connection string |
| `DATABASE_CONNECT_TIMEOUT` | `5s` | Initial database timeout |
| `SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown deadline |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis connection string |
| `REDIRECT_CACHE_TTL` | `20m` | Cached redirect lifetime |
| `REDIS_TIMEOUT` | `500ms` | Redis operation timeout |
| `APP_PORT` | `8000` | Host port used by Compose |

All durations use Go duration syntax. Local Compose credentials are development-only example
values and require no external secrets.

## Docker Compose

```sh
docker compose up --build
```

Compose starts PostgreSQL, applies all migrations, then starts Redis and the application.
Set another host port with `APP_PORT=18000 docker compose up --build`.

## Migrations

```sh
make migrate-up
make migrate-down
make migrate-version
```

The default migration URL addresses PostgreSQL inside the Compose network. Override it with
`MIGRATE_DATABASE_URL` when needed. With standalone Compose, add `COMPOSE=docker-compose`.

The schema contains `urls` and `clicks`. Click rows reference URLs with `ON DELETE CASCADE`.

## API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/health` | Process liveness |
| `GET` | `/ready` | PostgreSQL readiness |
| `POST` | `/api/v1/urls` | Create a short link |
| `GET` | `/api/v1/urls/{id}` | Get a link by ID |
| `GET` | `/r/{short_key}` | Record a click and return `302` |
| `GET` | `/api/v1/stats/{short_key}` | Click totals, unique IPs, and last click time |

Create a link:

```sh
curl -X POST http://localhost:8000/api/v1/urls \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://example.com","custom_alias":"example1"}'
```

On redirect, the service reads Redis first and falls back to PostgreSQL on a miss or Redis
failure, then best-effort repopulates the cache. Click analytics store the first
`X-Forwarded-For` IP (or `RemoteAddr`), `User-Agent`, and `Referer`. Statistics count all
clicks, distinct non-empty IPs, and the latest click timestamp.

## Testing and CI

```sh
make check
```

Repository integration tests run when `TEST_DATABASE_URL` is set. GitHub Actions runs tests,
vet, Go build, and Docker build for every push and pull request.
