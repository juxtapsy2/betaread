"""Internal API endpoint tests."""

from __future__ import annotations

from fastapi.testclient import TestClient

from app.core.config import settings
from app.main import app
from tests.synthetic import synthetic_wall_png

client = TestClient(app)


def test_hold_detection_returns_result() -> None:
    response = client.post(
        "/internal/v1/hold-detection",
        files={"image": ("wall.png", synthetic_wall_png(), "image/png")},
    )
    assert response.status_code == 200, response.text
    body = response.json()
    assert body["width"] == 480
    assert body["height"] == 640
    assert len(body["color_groups"]) == 2
    assert len(body["holds"]) == 5
    for hold in body["holds"]:
        assert 0 <= hold["confidence"] <= 1
        assert 0 <= hold["x"] <= 1


def test_hold_detection_rejects_invalid_image() -> None:
    response = client.post(
        "/internal/v1/hold-detection",
        files={"image": ("wall.png", b"not an image", "image/png")},
    )
    assert response.status_code == 422


def test_hold_detection_rejects_missing_file() -> None:
    response = client.post("/internal/v1/hold-detection")
    assert response.status_code == 422


def test_hold_detection_rejects_oversized_image(monkeypatch) -> None:
    monkeypatch.setattr(settings, "max_image_bytes", 16)
    response = client.post(
        "/internal/v1/hold-detection",
        files={"image": ("wall.png", synthetic_wall_png(), "image/png")},
    )
    assert response.status_code == 413


def test_beta_sequence_returns_steps() -> None:
    response = client.post(
        "/internal/v1/beta-sequence",
        json={
            "holds": [
                {"index": 0, "x": 0.5, "y": 0.3, "w": 0.05, "h": 0.04},
                {"index": 1, "x": 0.5, "y": 0.6, "w": 0.05, "h": 0.04},
                {"index": 2, "x": 0.5, "y": 0.9, "w": 0.05, "h": 0.04},
            ],
            "image_width": 480,
            "image_height": 640,
        },
    )
    assert response.status_code == 200, response.text
    body = response.json()
    assert [step["hold_index"] for step in body["steps"]] == [2, 1, 0]
    assert body["notes"]


def test_beta_sequence_rejects_empty_holds() -> None:
    response = client.post("/internal/v1/beta-sequence", json={"holds": []})
    assert response.status_code == 422


def test_beta_sequence_rejects_out_of_range_hold() -> None:
    response = client.post(
        "/internal/v1/beta-sequence",
        json={"holds": [{"index": 0, "x": 1.5, "y": 0.5, "w": 0.1, "h": 0.1}]},
    )
    assert response.status_code == 422
