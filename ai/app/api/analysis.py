"""Internal hold-detection and Beta-sequence endpoints."""

from __future__ import annotations

from fastapi import APIRouter, File, HTTPException, UploadFile

from app.core.config import settings
from app.pipelines.beta_sequence import infer_sequence
from app.pipelines.hold_detection import ImageDecodeError, detect_holds
from app.schemas.analysis import DetectionResponse, SequenceRequest, SequenceResponse

router = APIRouter(tags=["analysis"])


@router.post("/hold-detection", response_model=DetectionResponse)
async def hold_detection(image: UploadFile = File(...)) -> DetectionResponse:
    """Detect holds and their color groups in an uploaded wall image."""
    data = await image.read(settings.max_image_bytes + 1)
    if len(data) > settings.max_image_bytes:
        raise HTTPException(
            status_code=413,
            detail=f"image exceeds {settings.max_image_bytes} bytes",
        )
    if not data:
        raise HTTPException(status_code=422, detail="image is empty")

    try:
        return detect_holds(data, settings)
    except ImageDecodeError as exc:
        raise HTTPException(status_code=422, detail=str(exc)) from exc


@router.post("/beta-sequence", response_model=SequenceResponse)
async def beta_sequence(request: SequenceRequest) -> SequenceResponse:
    """Infer a suggested hold sequence for a set of holds."""
    return infer_sequence(request, settings)
