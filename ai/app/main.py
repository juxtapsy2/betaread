from contextlib import asynccontextmanager

from fastapi import FastAPI

from app import __version__
from app.api.analysis import router as analysis_router
from app.api.health import router as health_router
from app.core.color_names import load_palette
from app.core.config import settings
from app.pipelines.hold_detection.model import get_detector


@asynccontextmanager
async def lifespan(_: FastAPI):
    # Fail fast when the domain color palette or hold model is missing.
    load_palette(settings.color_palette_path)
    get_detector(settings)
    yield


def create_app() -> FastAPI:
    app = FastAPI(
        title="Bouldering Beta AI Service",
        version=__version__,
        description=(
            "Internal AI processing service. Not exposed to mobile clients; "
            "the Go backend is the only consumer."
        ),
        lifespan=lifespan,
    )
    app.include_router(health_router, prefix="/internal/v1")
    app.include_router(analysis_router, prefix="/internal/v1")
    return app


app = create_app()
