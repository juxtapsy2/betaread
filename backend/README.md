# Go Backend

Gin + pgx HTTP API for the Bouldering Beta Assistant. Owns authentication, domain data, the analysis job lifecycle, storage integration, and AI service orchestration (later milestones).

## Layout

```text
cmd/api/              entry point (config load, migrations, HTTP server, graceful shutdown)
internal/config/      environment configuration + validation
internal/handler/     HTTP handlers and router
internal/middleware/  HTTP middleware (request ID)
internal/repository/  PostgreSQL pool
internal/migrate/     migration runner (advisory-locked, transactional)
migrations/           embedded SQL migrations (NNNN_name.sql)
api/openapi.yaml      public API contract
```

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `DATABASE_URL` | yes | — | PostgreSQL connection string |
| `HTTP_ADDR` | no | `:8080` | Listen address |
| `GIN_MODE` | no | `release` | `debug`, `release`, or `test` |
| `CORS_ALLOWED_ORIGINS` | no | — (CORS disabled) | Comma-separated browser origins allowed by CORS, e.g. `http://localhost:8081` |

Startup fails fast when required configuration is missing.

## Endpoints

Documented in `api/openapi.yaml`:

- `GET /api/v1/health/live` — liveness (no dependencies).
- `GET /api/v1/health/ready` — readiness (pings PostgreSQL).

## Migrations

- Files live in `migrations/` and are embedded into the binary.
- Naming: `NNNN_snake_case.sql` (validated by the runner).
- Applied in order, each inside one transaction, recorded in `schema_migrations`.
- A session advisory lock makes concurrent runs safe.
- The API applies pending migrations at startup. Do not put `BEGIN`/`COMMIT` inside a migration file; the runner owns the transaction.

## Run

```bash
# Via Docker (preferred in the testing phase)
docker compose up --build api

# Locally (credentials from your .env at the repo root)
set -a; source ../.env; set +a
DATABASE_URL="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@localhost:$POSTGRES_PORT/$POSTGRES_DB?sslmode=disable" go run ./cmd/api
```

## Tests

```bash
go vet ./...
go test ./...

# Migration integration test requires a reachable database
# (credentials from your .env at the repo root):
set -a; source ../.env; set +a
TEST_DATABASE_URL="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@localhost:$POSTGRES_PORT/$POSTGRES_DB?sslmode=disable" go test ./internal/migrate
```
