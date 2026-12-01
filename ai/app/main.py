from fastapi import FastAPI

from app import __version__
from app.api.health import router as health_router


def create_app() -> FastAPI:
    app = FastAPI(
        title="Bouldering Beta AI Service",
        version=__version__,
        description=(
            "Internal AI processing service. Not exposed to mobile clients; "
            "the Go backend is the only consumer."
        ),
    )
    app.include_router(health_router, prefix="/internal/v1")
    return app


app = create_app()
