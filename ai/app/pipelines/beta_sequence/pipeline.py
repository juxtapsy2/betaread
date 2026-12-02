"""Beta sequence inference: a deterministic position-based heuristic.

The sequence starts at the lowest hold and repeatedly visits the nearest
unvisited hold (aspect-corrected normalized space). This is a heuristic
suggestion only — movement quality and technique are not analyzed.
"""

from __future__ import annotations

import math

from app.core.config import Settings
from app.schemas.analysis import SequenceHold, SequenceRequest, SequenceResponse, SequenceStep

# Uncertainty notes surfaced to the user alongside the suggestion.
_NOTE_POSITION_ONLY = (
    "Sequence inferred from hold positions only; movement and technique are not verified."
)
_NOTE_CONFIDENCE = "Per-step confidence reflects hop distance, not climb difficulty."
_NOTE_LARGE_HOPS = "Some steps span large distances and may be wrong."
_NOTE_SINGLE_HOLD = "Only one hold in this group; the sequence is trivial."


def infer_sequence(request: SequenceRequest, settings: Settings) -> SequenceResponse:
    """Infer a bottom-to-top visitation order for the given holds."""
    if len(request.holds) == 1:
        only = request.holds[0]
        return SequenceResponse(
            steps=[SequenceStep(position=1, hold_index=only.index, confidence=1.0)],
            overall_confidence=1.0,
            notes=[_NOTE_POSITION_ONLY, _NOTE_CONFIDENCE, _NOTE_SINGLE_HOLD],
        )

    aspect = _aspect_scale(request.image_width, request.image_height)
    centers = {hold.index: _center(hold, aspect) for hold in request.holds}
    remaining = sorted(
        request.holds,
        key=lambda hold: (-centers[hold.index][1], centers[hold.index][0], hold.index),
    )

    steps: list[SequenceStep] = []
    confidences: list[float] = []

    current = remaining.pop(0)
    steps.append(SequenceStep(position=1, hold_index=current.index, confidence=1.0))
    confidences.append(1.0)
    current_center = centers[current.index]

    while remaining:
        nearest_index = 0
        nearest_distance = float("inf")
        for candidate_index, hold in enumerate(remaining):
            distance = _distance(current_center, centers[hold.index])
            if distance < nearest_distance:
                nearest_distance = distance
                nearest_index = candidate_index
        nxt = remaining.pop(nearest_index)
        confidence = _step_confidence(nearest_distance, settings.beta_distance_scale)
        steps.append(
            SequenceStep(position=len(steps) + 1, hold_index=nxt.index, confidence=round(confidence, 4))
        )
        confidences.append(confidence)
        current_center = centers[nxt.index]

    overall = sum(confidences) / len(confidences)
    notes = [_NOTE_POSITION_ONLY, _NOTE_CONFIDENCE]
    if any(confidence < 0.5 for confidence in confidences[1:]):
        notes.append(_NOTE_LARGE_HOPS)

    return SequenceResponse(
        steps=steps,
        overall_confidence=round(overall, 4),
        notes=notes,
    )


def _center(hold: SequenceHold, aspect: tuple[float, float]) -> tuple[float, float]:
    """Hold center in aspect-corrected normalized coordinates."""
    cx = hold.x + hold.w / 2.0
    cy = hold.y + hold.h / 2.0
    return (cx * aspect[0], cy * aspect[1])


def _aspect_scale(width: int, height: int) -> tuple[float, float]:
    """Scale normalized axes so distances are comparable on non-square images."""
    if width <= 0 or height <= 0:
        return (1.0, 1.0)
    diagonal = math.sqrt(width * width + height * height)
    return (width / diagonal, height / diagonal)


def _distance(a: tuple[float, float], b: tuple[float, float]) -> float:
    return math.sqrt((a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2)


def _step_confidence(distance: float, scale: float) -> float:
    if scale <= 0:
        return 1.0
    return max(0.05, min(1.0, 1.0 / (1.0 + distance / scale)))
