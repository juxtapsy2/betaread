# Python AI Service

FastAPI service owning image preprocessing, hold detection, color classification, and Beta inference. It exposes **internal** endpoints consumed only by the Go backend — never by the mobile app.

## Layout

```text
app/main.py                     application factory + lifespan validation
app/core/                       environment configuration (pydantic-settings), color palette
app/api/                        routers (health, analysis)
app/schemas/                    request/response models (internal contract)
app/pipelines/hold_detection/   ONNX hold detector, decoding, color grouping
app/pipelines/beta_sequence/    hold-sequence inference
models/hold-detector.onnx       hold detection weights (see below)
config/colors.json              basic color palette for route labels
tests/                          pytest suite
```

## Hold detection model

Detection reuses a trained model instead of hand-written CV rules:

- **Model:** YOLOv8n fine-tuned on the freeclimbs v2 climbing-hold dataset, exported to ONNX.
- **Source:** https://huggingface.co/jwlarocque/yolov8n-freeclimbs-detect-2 (`yolov8n-freeclimbs-detect-2-fp32.onnx`)
- **License:** AGPL-3.0 (inherited from Ultralytics YOLOv8 — see the model card). The weights are stored at `models/hold-detector.onnx`.
- **Runtime:** ONNX Runtime on CPU; the session is loaded once at startup (fail fast when the file is missing) and reused for every request.

Post-processing (letterboxing, confidence threshold, NMS) lives in `app/pipelines/hold_detection/model.py`. Per-hold mean color extraction and greedy route color grouping stay in `pipeline.py`.

Accepted image formats: JPEG, PNG, WebP (OpenCV) and AVIF (Pillow + pillow-avif-plugin).

## Configuration

| Variable | Default | Description |
|---|---|---|
| `SERVICE_NAME` | `betaread-ai` | Reported by health endpoints |
| `LOG_LEVEL` | `info` | Uvicorn/log level |
| `MAX_IMAGE_BYTES` | `10485760` | Upload size limit before decode (413) |
| `HOLD_MODEL_PATH` | `models/hold-detector.onnx` | ONNX hold detector weights |
| `HOLD_MODEL_INPUT_SIZE` | `2560` | Static input size expected by the model |
| `HOLD_MODEL_CONFIDENCE` | `0.25` | Minimum detection score before NMS |
| `HOLD_MODEL_NMS_IOU` | `0.45` | IoU threshold for NMS |
| `HOLD_MODEL_MAX_DETECTIONS` | `300` | Upper bound on detections per image |
| `COLOR_GROUP_DISTANCE` | `60` | Max RGB distance to merge holds into one route color group |
| `BETA_DISTANCE_SCALE` | `0.25` | Confidence decay scale for Beta hop distances |
| `COLOR_PALETTE_PATH` | `config/colors.json` | Basic color names for route labels |

Startup fails fast when the palette or the model file is missing.

## Endpoints

- `GET /internal/v1/health/live` — liveness.
- `GET /internal/v1/health/ready` — readiness.
- `POST /internal/v1/hold-detection` — multipart `image` → color groups + holds (normalized bboxes, confidence).
- `POST /internal/v1/beta-sequence` — hold list → suggested ordered sequence with uncertainty notes.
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

The suite covers the synthetic wall, decode failures, AVIF, and sanity bounds on the sample photos in `assets/` (skipped when that directory is absent).
