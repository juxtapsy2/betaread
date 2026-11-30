
# System Architecture

## 1. Overview

Bouldering Beta Assistant is a mobile-first application built with:

- React Native + TypeScript for the mobile application.
- Go + Gin for the primary backend.
- Python + FastAPI for computer vision and AI processing.
- PostgreSQL for persistent application data.
- S3-compatible storage for media assets.

The system follows a modular architecture with clearly separated responsibilities.

Go is the primary application backend. Python is an independent AI processing service.

Do not introduce microservices for ordinary application modules.

## 2. High-Level Architecture

```mermaid
flowchart TD
    Mobile["React Native Mobile App"]
    API["Go Backend - Gin"]
    DB[("PostgreSQL")]
    Storage["Object Storage"]
    Queue["Background Job Queue"]
    AI["Python AI Service"]
    Models["CV / ML Models"]

    Mobile <-->|"HTTPS / REST"| API
    API <--> DB
    API <--> Storage
    API --> Queue
    Queue --> AI
    AI <--> Storage
    AI --> Models
    AI -->|"Structured results"| API
```

### Component Responsibilities

#### Mobile Application

- UI and navigation.
- Authentication.
- Camera and media permissions.
- Image/video capture.
- Media upload.
- Beta visualization.
- AI result visualization.
- User corrections and feedback.

#### Go Backend

- Application authentication and authorization.
- User management.
- Route and climbing wall management.
- Beta and analysis management.
- API endpoints.
- Database access.
- Object storage integration.
- AI job orchestration.
- Analysis result persistence.

#### Python AI Service

- Image and video preprocessing.
- Hold detection and segmentation.
- Hold color classification.
- Route hold identification.
- Beta sequence inference.
- Human pose estimation.
- Movement recognition.
- Technique analysis.
- Training recommendation feature extraction.

## 3. Repository Structure

```text
bouldering-beta/
│
├── AGENTS.md
├── ARCHITECTURE.md
├── context.md
├── docker-compose.yml
│
├── .opencode/
│   └── agents/
│       ├── backend.md
│       ├── frontend.md
│       ├── fullstack.md
│       └── reviewer.md
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   │
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── repository/
│   │   ├── service/
│   │   ├── storage/
│   │   ├── ai/
│   │   └── worker/
│   │
│   ├── migrations/
│   ├── api/
│   │   └── openapi.yaml
│   ├── go.mod
│   └── README.md
│
├── mobile/
│   ├── app/
│   ├── src/
│   │   ├── api/
│   │   ├── components/
│   │   ├── features/
│   │   ├── hooks/
│   │   ├── navigation/
│   │   ├── screens/
│   │   ├── services/
│   │   ├── store/
│   │   ├── theme/
│   │   ├── types/
│   │   └── utils/
│   │
│   ├── assets/
│   ├── app.json
│   ├── package.json
│   └── README.md
│
├── ai/
│   ├── app/
│   │   ├── api/
│   │   ├── core/
│   │   ├── schemas/
│   │   ├── pipelines/
│   │   │   ├── hold_detection/
│   │   │   └── climbing_analysis/
│   │   ├── models/
│   │   └── services/
│   │
│   ├── tests/
│   ├── requirements.txt
│   └── README.md
│
└── docs/
    ├── decisions/
    ├── api/
    └── ai/
```

This is the intended logical structure. Create directories and files when their implementation is needed rather than generating empty modules prematurely.

## 4. Backend Architecture

Use a modular monolith.

Suggested dependency direction:

```text
HTTP Handler
    |
    v
Application Service
    |
    v
Domain
    |
    v
Repository / External Integrations
```

### Modules

#### Authentication

- Registration and login.
- Authentication middleware.
- Authorization.
- User identity.

#### Users

- User profiles.
- Climbing preferences.
- User settings.

#### Gyms and Walls

- Climbing gyms.
- Climbing walls.
- Wall images and metadata.
- Wall-specific configuration when needed.

#### Routes

- Climbing route information.
- Grade.
- Hold color.
- Route metadata.
- Start and finish information.

#### Beta

- Detected holds.
- Hold coordinates.
- Route identification.
- Suggested climbing sequence.
- Beta annotations.
- User corrections.

#### Analysis

- Analysis job lifecycle.
- Media references.
- Processing status.
- Analysis results.
- User feedback.

### Data Access

Use pgx for PostgreSQL access.

Keep SQL and database operations in the repository layer.

Use migrations for schema changes.

Avoid coupling domain logic to database implementation details.

## 5. Mobile Architecture

React Native + TypeScript + Expo.

Organize code by feature and shared responsibility.

Prefer feature-oriented components over a large collection of unrelated global components.

### Important Mobile Features

- Authentication.
- Home and route discovery.
- Camera capture.
- Image upload.
- Hold detection visualization.
- Beta sequence visualization.
- Video playback.
- Climbing analysis.
- User profile and history.

### Camera and Media Processing

The mobile application is responsible for capturing and uploading media.

Do not assume that all computer vision processing must happen on the device.

Initially, expensive detection and inference should be performed by the AI service.

On-device inference can be introduced selectively when latency, connectivity, or privacy requirements justify it.

## 6. AI Architecture

Python service with FastAPI.

Keep inference and preprocessing independent of the API layer.

### Phase 1: Hold Detection and Beta Generation

Input:

- Wall image.
- Optional wall metadata.
- Optional selected hold color.
- Optional user-provided route information.

Processing:

1. Validate and preprocess the image.
2. Detect or segment climbing holds.
3. Extract hold regions and coordinates.
4. Estimate hold colors.
5. Group holds by color.
6. Select the intended route's hold group.
7. Infer a possible climbing sequence.
8. Return structured results with confidence and uncertainty.

Important considerations:

- Lighting can affect color classification.
- Shadows and reflections can cause false detections.
- Different holds can have similar colors.
- Holds may overlap or be partially occluded.
- Wall texture can be confused with hold regions.
- Holds of the same color are not necessarily part of the same route.
- Hold color alone cannot establish the correct movement sequence.

Allow manual hold selection, correction, and confirmation.

Do not assume the route sequence is known simply because its holds have been detected.

### Beta Result

The AI result should conceptually contain:

- Detected holds.
- Hold identifiers.
- Bounding boxes or segmentation masks.
- Normalized image coordinates.
- Estimated colors.
- Detection confidence.
- Suggested start holds, when identifiable.
- Suggested finish holds, when identifiable.
- Suggested sequence.
- Sequence confidence and uncertainty.
- Processing metadata.

Use explicit versioned contracts for AI results.

### Phase 2: Climbing Technique Analysis

Input:

- Climbing video.
- Associated route and Beta, when available.
- Optional user-provided context.

Processing:

1. Extract or sample video frames.
2. Estimate body pose.
3. Track body landmarks across time.
4. Detect movement events.
5. Associate limb movement with holds when possible.
6. Analyze body positioning and movement patterns.
7. Identify potential technique issues.
8. Generate improvement suggestions.

Potential techniques:

- Flagging.
- Heel hooks.
- Toe hooks.
- Drop knees.
- Hip rotation.
- Deadpoints.
- Dynos.
- Matching.
- Balance and weight transfer.

Do not claim a technique or mistake was observed without sufficient visual evidence.

Recommendations must distinguish between:
- Observed facts.
- Model predictions.
- Inferred technique issues.
- Suggested improvements.

Do not treat a visual technique assessment as a definitive measurement of strength, injury risk, or physical capability.

## 7. Asynchronous Processing

Image and video analysis may take longer than ordinary API requests.

Use an asynchronous job lifecycle.

Suggested states:

```text
PENDING
   |
   v
PROCESSING
   |
   +------> COMPLETED
   |
   +------> FAILED
```

Go owns the authoritative job lifecycle.

The AI service processes jobs and returns structured results.

The queue is an implementation detail, not the source of truth for job status.

Requirements:

- Idempotent job handling where appropriate.
- Configurable retries.
- Processing timeouts.
- Failure reporting.
- Resource limits.
- Duplicate processing protection.
- Result persistence.
- Job status retrieval.

Do not introduce a distributed orchestration platform unless actual requirements justify it.

## 8. Storage Strategy

PostgreSQL:

- Users.
- Gyms.
- Walls.
- Routes.
- Holds and Beta metadata.
- Analysis jobs.
- Analysis results.
- User feedback.

Object storage:

- Original wall images.
- Uploaded climbing videos.
- Processed images.
- Annotated Beta images.
- Generated analysis artifacts.

Avoid storing large binary media directly in PostgreSQL.

Store object references and metadata in the database.

## 9. API Design

The Go backend exposes the public API.

The mobile application communicates only with Go.

The Python service exposes internal processing interfaces.

Do not expose internal AI endpoints to mobile clients.

Use OpenAPI to document public API contracts.

Potential API resource groups:

```text
/api/v1/auth
/api/v1/users
/api/v1/gyms
/api/v1/walls
/api/v1/routes
/api/v1/beta
/api/v1/analysis
/api/v1/uploads
```

These are proposed resource groups, not a requirement to implement all endpoints immediately.

## 10. Security

- Authenticate all protected resources.
- Authorize access to user-owned media and results.
- Validate uploaded content.
- Restrict upload size and processing duration.
- Use short-lived signed storage URLs where appropriate.
- Keep AI services on internal network boundaries.
- Protect service-to-service communication.
- Do not expose secrets in logs.
- Define media retention and deletion behavior.

## 11. Scalability and Performance

Start with the simplest architecture that satisfies actual requirements.

Priorities:

- Keep ordinary API requests lightweight.
- Offload expensive image/video processing.
- Avoid loading entire videos into memory.
- Reuse loaded models in AI workers.
- Configure processing concurrency and resource limits.
- Optimize media sizes and image resolutions.
- Avoid unnecessary frame processing.
- Monitor AI processing latency and failure rates.

Do not introduce Kubernetes, microservices, or GPU infrastructure prematurely.

## 12. Architecture Decision Policy

Any major architectural change should be documented in `docs/decisions/`.

Examples:

- Changing the database.
- Introducing a new queue.
- Moving inference on-device.
- Replacing the model-serving approach.
- Changing service communication.
- Introducing a distributed architecture.

Agents must inspect existing decisions before proposing alternatives.
