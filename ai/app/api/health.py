from fastapi import APIRouter

from app.core.config import settings
from app.schemas.health import HealthResponse

router = APIRouter(prefix="/health", tags=["health"])


@router.get("/live", response_model=HealthResponse)
async def live() -> HealthResponse:
    """Liveness probe: the process is running."""
    return HealthResponse(status="ok", service=settings.service_name)


@router.get("/ready", response_model=HealthResponse)
async def ready() -> HealthResponse:
    """Readiness probe: dependencies (models, stores) are available.

    Phase 1 pipelines register their readiness checks here once implemented;
    with no external dependencies yet, the service is ready once started.
    """
    return HealthResponse(status="ready", service=settings.service_name)
