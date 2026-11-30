
# Project-wide Agent Instructions

## 1. Project Overview

This project is a mobile-first Bouldering Beta Assistant.

The application has two development phases:

- Phase 1: Detect climbing holds, identify routes based on hold colors, and generate climbing Beta.
- Phase 2: Analyze climbing movements, detect potential technique errors, and provide actionable improvement recommendations.

The primary technology stack:

- Mobile: React Native + TypeScript + Expo
- Backend: Go + Gin
- Database: PostgreSQL
- AI service: Python + FastAPI
- Computer Vision: OpenCV and suitable detection/segmentation models
- ML: PyTorch
- Storage: S3-compatible object storage
- API: REST + OpenAPI
- Deployment: Docker

Read `ARCHITECTURE.md` and `context.md` before implementing any non-trivial feature.

## 2. Core Engineering Principles

### 2.1 Understand Before Implementing

Follow this workflow:

1. Understand the requested feature and expected behavior.
2. Inspect the existing codebase and relevant documentation.
3. Identify affected modules and architectural boundaries.
4. Create a concise implementation plan for non-trivial changes.
5. Implement the simplest maintainable solution.
6. Run relevant tests, linting, and validation.
7. Summarize changes, test results, and outstanding concerns.

Do not modify code before understanding its existing implementation.

Do not assume that a feature, module, API, or database structure exists without inspecting the repository.

### 2.2 Simplicity and Maintainability

- Prefer simple, readable, maintainable solutions.
- Follow existing project conventions.
- Avoid premature abstraction and unnecessary design patterns.
- Do not introduce additional dependencies without a clear technical justification.
- Avoid overengineering for hypothetical future requirements.
- Keep functions focused and responsibilities explicit.
- Avoid unnecessary indirection and excessive interface definitions.
- Do not duplicate business logic across modules.
- Prefer composition over complicated inheritance or abstraction hierarchies.

Do not implement Phase 2 functionality while working on Phase 1 unless explicitly requested.

### 2.3 No Hardcoding

Never hardcode application-specific or environment-specific values into implementation logic.

This includes:

- API URLs and service endpoints.
- Database connection information.
- Credentials, tokens, and secrets.
- Environment-specific configuration.
- Business rules and configurable thresholds.
- Route grades and grading rules.
- AI model paths and model configuration.
- File storage locations.
- Hold colors, color mappings, and detection thresholds.
- Training recommendations and scoring weights.
- Timeouts, retry policies, and processing limits.

Use appropriate configuration sources:

- Environment variables for deployment-specific configuration.
- Configuration files for structured application settings when appropriate.
- Database records for persistent and user-managed business data.
- Constants for genuinely invariant technical values.
- Explicit domain configuration for configurable business rules.

Never replace a missing configuration with an arbitrary fallback that silently changes business behavior.

Validate required configuration during application startup.

### 2.4 Preserve Existing Work

- Do not overwrite unrelated user changes.
- Do not delete existing functionality without explicit justification.
- Do not perform destructive operations without approval.
- Do not modify generated files manually unless required by the tooling.
- Avoid broad refactoring when implementing a localized feature.
- Never assume that uncommitted changes are disposable.

## 3. Architecture Boundaries

The project contains three primary application components:

### Mobile Application

Responsible for:

- User interface and navigation.
- Authentication flows.
- Camera and media permissions.
- Image and video capture.
- Media upload.
- Beta visualization.
- AI analysis result presentation.
- User interaction and manual corrections.

The mobile application must not contain authoritative business logic or duplicate backend validation.

### Go Backend

Responsible for:

- Authentication and authorization.
- User and profile management.
- Climbing gym and route management.
- Beta management.
- Analysis job lifecycle.
- Database access.
- File storage integration.
- API contracts.
- AI service orchestration.
- Result persistence and retrieval.

Go is the primary owner of application business logic.

### Python AI Service

Responsible for:

- Image and video preprocessing.
- Climbing hold detection.
- Hold segmentation and classification.
- Pose estimation.
- Movement analysis.
- Model inference.
- AI-specific processing pipelines.
- Returning structured analysis results.

The AI service must not independently own application authentication, user management, or core business entities.

Keep communication between Go and Python behind explicit service contracts.

## 4. Backend Development Rules

Use idiomatic Go.

- Follow standard Go project conventions.
- Use `context.Context` for operations involving databases, network requests, and long-running operations.
- Propagate context through service and repository layers.
- Handle errors explicitly.
- Wrap errors with useful context.
- Avoid ignored errors.
- Avoid unnecessary global mutable state.
- Keep HTTP handlers thin.
- Put business logic in service/use-case layers.
- Keep database operations in repository/data-access layers.
- Validate input at application boundaries.
- Use transactions when multiple database operations must be atomic.
- Avoid exposing database models directly as API response contracts.
- Use dependency injection through explicit constructors where useful.
- Do not introduce unnecessary interfaces for implementations with no real abstraction requirement.

Never put business logic in HTTP handlers or SQL repository methods.

## 5. Mobile Development Rules

Use React Native with TypeScript.

- Enable strict TypeScript checking.
- Prefer functional components and hooks.
- Keep components focused on a single responsibility.
- Separate UI components from business logic.
- Extract reusable hooks when there is genuine shared behavior.
- Keep API communication in a dedicated API/client layer.
- Keep navigation definitions organized.
- Avoid large monolithic components.
- Handle loading, error, empty, and success states.
- Handle camera and media permissions explicitly.
- Handle network interruptions and upload failures.
- Avoid blocking the UI thread with expensive processing.
- Clean up subscriptions, listeners, and resources appropriately.

Use established project conventions before introducing new state-management or UI libraries.

Do not introduce unnecessary dependencies.

## 6. Python and AI Development Rules

Use Python with clear separation between:

- API layer.
- Processing pipelines.
- Model inference.
- Image/video preprocessing.
- Domain-specific analysis.
- Configuration.
- Tests.

Additional requirements:

- Use type hints for public functions and important data structures.
- Validate external inputs.
- Keep model loading separate from request handling.
- Avoid reloading models for every request.
- Handle model initialization and inference errors explicitly.
- Make processing resource limits configurable.
- Avoid loading entire large videos into memory unnecessarily.
- Support deterministic and reproducible tests where possible.
- Separate model inference from post-processing and business interpretation.
- Return structured results with explicit confidence and uncertainty information.

Do not assume an AI prediction is correct merely because a model returns a result.

Do not fabricate observations, climbing techniques, hold contacts, or movement sequences.

## 7. API and Integration Rules

- Keep API contracts explicit and documented.
- Follow consistent request and response conventions.
- Validate requests on the backend.
- Use appropriate HTTP status codes.
- Avoid leaking internal errors.
- Keep AI service contracts independent of internal implementation details.
- Use stable identifiers for resources and processing jobs.
- Support asynchronous job states where processing is expensive.
- Handle duplicate requests safely where appropriate.
- Design upload and processing flows to tolerate network interruptions.

Do not allow the mobile application to call internal AI service endpoints directly.

## 8. Database Rules

- Use PostgreSQL as the primary relational database.
- Keep schema changes in version-controlled migrations.
- Use explicit foreign keys and constraints.
- Add indexes based on query patterns.
- Avoid unnecessary JSON storage for relational data.
- Use transactions for operations requiring consistency.
- Avoid N+1 query patterns.
- Never modify the database schema without a migration.
- Do not silently discard existing data during migrations.

Keep database models, domain entities, and API DTOs separated when their responsibilities differ.

## 9. Testing Requirements

Prioritize tests around business-critical behavior.

### Go
- Unit tests for business logic.
- Repository integration tests.
- HTTP handler tests.
- Validation and error-handling tests.

### React Native
- Tests for important components and hooks.
- API integration behavior.
- Navigation and user-flow tests.
- Permission and failure-state handling.

### Python
- Unit tests for preprocessing and post-processing.
- Model adapter tests.
- Detection result validation.
- Pipeline integration tests.
- Edge cases involving missing or ambiguous detections.

Mock external dependencies when appropriate.

Do not write tests that simply reproduce implementation details without verifying behavior.

Do not claim tests passed unless they were actually executed.

## 10. Security and Privacy

- Never expose credentials or secrets.
- Never commit API keys or private configuration.
- Validate uploaded file types and sizes.
- Enforce authorization for user-owned resources.
- Avoid trusting client-provided file paths or ownership identifiers.
- Apply appropriate storage access controls.
- Avoid logging sensitive user data.
- Handle user media according to explicit retention and deletion policies.
- Never expose internal AI infrastructure publicly without authorization.

## 11. Documentation

Update documentation when changes affect:

- Architecture.
- Module responsibilities.
- API contracts.
- Database schemas.
- Environment configuration.
- Development setup.
- Processing pipelines.
- Major technical decisions.

Keep documentation consistent with actual implementation.

Do not document hypothetical functionality as already implemented.

Use `ARCHITECTURE.md` for technical architecture and `context.md` for product scope, decisions, and roadmap.

## 12. Agent Collaboration

Available agents:

- `backend`: Go backend development.
- `frontend`: React Native development.
- `fullstack`: Cross-layer implementation and integration.
- `reviewer`: Read-only code and architecture review.

Rules:

- Respect each agent's assigned responsibilities.
- Do not modify another agent's work outside the assigned scope.
- Communicate assumptions and dependencies explicitly.
- Do not independently redefine shared API contracts.
- Identify conflicts before integration.
- Do not assume another agent has completed work without checking.

The user controls task assignment and orchestration.

Do not automatically delegate tasks or create additional agents unless explicitly requested.

## 13. Git and Version Control

The user controls all version-control operations.

Do not create commits, push changes, merge branches, rebase, reset, tag, or modify Git history unless explicitly requested.

Do not use Git operations to discard user changes.

## 14. Completion Report

When finishing a task, provide:

0. Start the sentence with "Dear Beeru"
1. Summary of implemented changes.
2. Important files created or modified.
3. Tests and validation performed.
4. Known limitations or outstanding issues.
5. Any follow-up decisions required from the user.

Be precise. Do not claim completion of functionality that is only partially implemented.
