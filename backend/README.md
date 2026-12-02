# Go Backend

Gin + pgx HTTP API for the Bouldering Beta Assistant. Owns authentication, domain data, the analysis job lifecycle, storage integration, and AI service orchestration.

## Layout

```text
cmd/api/              entry point (config load, migrations, HTTP server, graceful shutdown)
internal/config/      environment configuration + validation
internal/storage/     S3-compatible object storage client
internal/ai/          AI service client (hold detection, Beta sequence)
internal/service/     business logic (uploads, analysis jobs, corrections)
internal/repository/  PostgreSQL data access
internal/handler/     HTTP handlers and router
internal/middleware/  HTTP middleware (request ID)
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
| `STORAGE_ENDPOINT` | yes | — | S3-compatible endpoint, e.g. `http://minio:9000` |
| `STORAGE_ACCESS_KEY` | yes | — | Object storage access key |
| `STORAGE_SECRET_KEY` | yes | — | Object storage secret key |
| `STORAGE_BUCKET` | yes | — | Bucket name (created at startup when missing) |
| `STORAGE_USE_SSL` | no | `true` | Use HTTPS for the storage endpoint |
| `AI_SERVICE_URL` | yes | — | Internal AI service base URL, e.g. `http://ai:8000` |
| `UPLOAD_MAX_BYTES` | no | `10485760` | Maximum accepted upload size (413 above it) |
| `ANALYSIS_TIMEOUT_SECONDS` | no | `120` | Per-analysis AI processing timeout |

Startup fails fast when required configuration is missing.

## Endpoints

Documented in `api/openapi.yaml`:

- `GET /api/v1/health/live` — liveness (no dependencies).
- `GET /api/v1/health/ready` — readiness (pings PostgreSQL).
- `POST /api/v1/uploads` — store a wall image; bytes are sniffed, not trusted. Accepted formats: JPEG, PNG, WebP, AVIF.
- `GET /api/v1/uploads/{uploadId}/image` — stream the stored image.
- `GET/POST /api/v1/analyses` — list/start detection analyses (async job: pending → processing → completed/failed).
- `GET /api/v1/analyses/{analysisId}` — analysis detail (color groups, holds, Beta).
- `POST/PATCH /api/v1/analyses/{analysisId}/beta` — generate/confirm the suggested Beta.
- `POST/DELETE/PATCH /api/v1/analyses/{analysisId}/holds[...]` — manual hold corrections (invalidate the Beta).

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
