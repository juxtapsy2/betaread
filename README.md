# Bouldering Beta Assistant

Mobile-first bouldering app: capture a wall image, detect climbing holds, identify a route by hold color, and get a suggested climbing Beta.

- `ARCHITECTURE.md` — system architecture.
- `context.md` — product scope, decisions, roadmap.
- `AGENTS.md` — engineering rules.

## Stack

| Component | Technology |
|---|---|
| Mobile app | React Native + TypeScript + Expo (Expo Router) |
| Backend | Go + Gin, PostgreSQL (pgx) |
| AI service | Python + FastAPI |
| Object storage | S3-compatible (MinIO in local dev) |

## Repository layout

```text
backend/   Go API (Gin, pgx, migrations, OpenAPI contract)
ai/        Python AI service (FastAPI, pipelines later)
mobile/    Expo application
docs/      Architecture decision records and API/AI docs
```

## Quick start (testing phase — everything via Docker)

```bash
cp .env.example .env
# REQUIRED: set POSTGRES_PASSWORD and MINIO_ROOT_PASSWORD in .env
# (generate with: openssl rand -hex 16)
docker compose up --build
```

| Service | URL | Health check |
|---|---|---|
| Go backend | http://localhost:8080 | `GET /api/v1/health/live` |
| Python AI service | http://localhost:8000 | `GET /internal/v1/health/live` |
| Expo web UI | http://localhost:8081 | `GET /` |
| PostgreSQL | localhost:5432 | `pg_isready` (healthcheck) |
| MinIO API / console | http://localhost:9000 / :9001 | `GET /minio/health/live` |

```bash
docker compose ps
curl http://localhost:8080/api/v1/health/ready
curl http://localhost:8000/internal/v1/health/ready
```

The backend applies pending SQL migrations automatically on startup.

Browser origins are controlled by `CORS_ALLOWED_ORIGINS` (default
`http://localhost:8081`, matching the web UI). When you change `WEB_PORT` or
access the UI from another device, update `CORS_ALLOWED_ORIGINS` and
`EXPO_PUBLIC_API_URL` in `.env` to match.

> The mobile app also runs on the host for device testing (Expo Go):
> `cd mobile && npm install && npx expo start`.

## Development

```bash
# Backend
cd backend && go test ./... && go vet ./...

# AI service
cd ai && python3 -m venv .venv && .venv/bin/pip install -r requirements.txt
.venv/bin/pytest

# Mobile
cd mobile && npx tsc --noEmit && npx expo lint && npx jest
```

Integration tests that need PostgreSQL run only when `TEST_DATABASE_URL` is set
(use the credentials you configured in `.env`):

```bash
cd backend
TEST_DATABASE_URL='postgres://<user>:<password>@localhost:5432/<db>?sslmode=disable' go test ./internal/migrate
```
