"""Beta sequence inference tests."""

from __future__ import annotations

from app.core.config import Settings
from app.pipelines.beta_sequence import infer_sequence
from app.schemas.analysis import SequenceHold, SequenceRequest


def _hold(index: int, x: float, y: float, w: float = 0.05, h: float = 0.04) -> SequenceHold:
    return SequenceHold(index=index, x=x, y=y, w=w, h=h)


def test_sequence_starts_at_lowest_hold_and_visits_nearest() -> None:
    # Three holds stacked vertically: bottom (y=0.9), middle (y=0.6), top (y=0.3).
    request = SequenceRequest(
        holds=[
            _hold(0, 0.5, 0.30),  # top
            _hold(1, 0.5, 0.60),  # middle
            _hold(2, 0.5, 0.90),  # bottom
        ],
        image_width=480,
        image_height=640,
    )

    result = infer_sequence(request, Settings())

    assert [step.hold_index for step in result.steps] == [2, 1, 0]
    assert [step.position for step in result.steps] == [1, 2, 3]
    assert all(0 < step.confidence <= 1 for step in result.steps)
    assert 0 < result.overall_confidence <= 1
    assert any("positions only" in note for note in result.notes)


def test_sequence_single_hold_is_trivial() -> None:
    request = SequenceRequest(holds=[_hold(3, 0.4, 0.8)])
    result = infer_sequence(request, Settings())

    assert len(result.steps) == 1
    assert result.steps[0].hold_index == 3
    assert result.steps[0].confidence == 1.0
    assert any("one hold" in note for note in result.notes)


def test_sequence_visits_nearest_neighbor_not_strictly_upwards() -> None:
    # Bottom hold first, then a hold far to the right, then one just above it.
    request = SequenceRequest(
        holds=[
            _hold(0, 0.10, 0.85),  # bottom-left: start
            _hold(1, 0.85, 0.40),  # right, far
            _hold(2, 0.15, 0.55),  # above the start: nearer to start than right hold
        ],
        image_width=480,
        image_height=640,
    )

    result = infer_sequence(request, Settings())

    # From bottom-left, hold 2 (above it) is closer than hold 1 (far right).
    assert [step.hold_index for step in result.steps] == [0, 2, 1]


def test_sequence_large_hops_add_uncertainty_note() -> None:
    request = SequenceRequest(
        holds=[
            _hold(0, 0.05, 0.95),
            _hold(1, 0.90, 0.05),
        ],
        image_width=480,
        image_height=640,
    )

    result = infer_sequence(request, Settings())

    assert any("large distances" in note for note in result.notes)
    assert result.overall_confidence < 1.0
