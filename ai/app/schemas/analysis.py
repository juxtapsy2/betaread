"""Contract schemas for the internal hold-detection and Beta-sequence endpoints."""

from __future__ import annotations

from pydantic import BaseModel, Field


class DetectedColorGroup(BaseModel):
    position: int = Field(ge=0, description="Stable display order within this response")
    rgb: tuple[int, int, int]
    label: str = Field(description="Nearest basic color name from the configured palette")


class DetectedHold(BaseModel):
    """One detected hold in normalized image coordinates (top-left origin)."""

    x: float = Field(ge=0, le=1)
    y: float = Field(ge=0, le=1)
    w: float = Field(gt=0, le=1)
    h: float = Field(gt=0, le=1)
    rgb: tuple[int, int, int]
    confidence: float = Field(ge=0, le=1)
    color_position: int = Field(ge=0, description="position of the owning color group")


class DetectionResponse(BaseModel):
    width: int = Field(gt=0, description="Original image width in pixels")
    height: int = Field(gt=0, description="Original image height in pixels")
    color_groups: list[DetectedColorGroup]
    holds: list[DetectedHold]


class SequenceHold(BaseModel):
    index: int = Field(ge=0, description="Echoed back by steps as hold_index")
    x: float = Field(ge=0, le=1)
    y: float = Field(ge=0, le=1)
    w: float = Field(gt=0, le=1)
    h: float = Field(gt=0, le=1)


class SequenceRequest(BaseModel):
    holds: list[SequenceHold] = Field(min_length=1)
    image_width: int = Field(default=0, ge=0, description="Optional original width for aspect-corrected distances")
    image_height: int = Field(default=0, ge=0, description="Optional original height for aspect-corrected distances")


class SequenceStep(BaseModel):
    position: int = Field(ge=1)
    hold_index: int = Field(ge=0)
    confidence: float = Field(ge=0, le=1)


class SequenceResponse(BaseModel):
    steps: list[SequenceStep] = Field(min_length=1)
    overall_confidence: float = Field(ge=0, le=1)
    notes: list[str] = Field(description="Uncertainty notes to surface to the user")
