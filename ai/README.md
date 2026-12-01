# Python AI Service

FastAPI service owning image/video preprocessing, hold detection, color classification, and Beta inference. It exposes **internal** endpoints consumed only by the Go backend — never by the mobile app.

## Layout

```text
app/main.py        application factory
app/core/          environment configuration (pydantic-settings)
app/api/           routers
app/schemas/       response/request models
tests/             pytest suite
```

Pipelines (`app/pipelines/`), models, and services are added with Milestone 3 features, not before.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `SERVICE_NAME` | `betaread-ai` | Reported by health endpoints |
| `LOG_LEVEL` | `info` | Uvicorn/log level |

## Endpoints

- `GET /internal/v1/health/live` — liveness.
- `GET /internal/v1/health/ready` — readiness (model/store checks land here when pipelines exist).
- `GET /openapi.json` — internal contract (auto-generated).

## Run

```bash
# Via Docker (preferred in the testing phase)
docker compose up --build ai

# Locally
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
.venv/bin/uvicorn app.main:app --reload --port 8000
```

## Tests

```bash
.venv/bin/pytest
```
