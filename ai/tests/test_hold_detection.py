"""Hold detection pipeline tests on synthetic and sample images."""

from __future__ import annotations

import io
from pathlib import Path

import pytest
from PIL import Image

import pillow_avif  # noqa: F401  # registers the AVIF encoder with Pillow

from app.core.color_names import load_palette, nearest_color_name
from app.core.config import Settings
from app.pipelines.hold_detection import ImageDecodeError, detect_holds
from tests.synthetic import synthetic_wall_png

REPO_ROOT = Path(__file__).resolve().parents[2]
ASSETS_DIR = REPO_ROOT / "assets"


@pytest.fixture()
def settings() -> Settings:
    # Resolve repository paths regardless of test working directory.
    ai_root = Path(__file__).resolve().parents[1]
    return Settings(
        color_palette_path=ai_root / "config" / "colors.json",
        hold_model_path=ai_root / "models" / "hold-detector.onnx",
    )


def test_detect_finds_expected_holds_and_groups(settings: Settings) -> None:
    result = detect_holds(synthetic_wall_png(), settings)

    assert result.width == 480
    assert result.height == 640
    assert len(result.color_groups) == 2
    assert len(result.holds) == 5

    labels = {group.label for group in result.color_groups}
    assert labels == {"blue", "red"}

    positions = {group.position for group in result.color_groups}
    assert positions == {0, 1}

    for hold in result.holds:
        assert 0 <= hold.x <= 1
        assert 0 <= hold.y <= 1
        assert 0 < hold.w <= 1
        assert 0 < hold.h <= 1
        assert 0 < hold.confidence <= 1
        hold_group = next(g for g in result.color_groups if g.position == hold.color_position)
        assert hold_group.label in {"blue", "red"}


def test_detect_is_deterministic(settings: Settings) -> None:
    image = synthetic_wall_png()
    first = detect_holds(image, settings)
    second = detect_holds(image, settings)
    assert first == second


def test_detect_rejects_garbage_bytes(settings: Settings) -> None:
    with pytest.raises(ImageDecodeError):
        detect_holds(b"definitely not an image", settings)


def test_detect_rejects_empty_bytes(settings: Settings) -> None:
    with pytest.raises(ImageDecodeError):
        detect_holds(b"", settings)


def test_detect_decodes_avif(settings: Settings) -> None:
    source = Image.open(io.BytesIO(synthetic_wall_png())).convert("RGB")
    buffer = io.BytesIO()
    source.save(buffer, format="AVIF")

    result = detect_holds(buffer.getvalue(), settings)

    assert result.width == 480
    assert result.height == 640
    assert len(result.holds) == 5


def test_detect_handles_large_images(settings: Settings) -> None:
    # Double-size canvas: letterbox-based inference must still find every hold.
    image = synthetic_wall_png(width=960, height=1280)
    result = detect_holds(image, settings)
    assert result.width == 960
    assert result.height == 1280
    assert len(result.holds) >= 5


@pytest.mark.skipif(not ASSETS_DIR.is_dir(), reason="sample assets not present")
def test_detect_on_sample_gym_photo(settings: Settings) -> None:
    image_bytes = (ASSETS_DIR / "climb.png").read_bytes()
    result = detect_holds(image_bytes, settings)

    # The classical pipeline reported 301 false holds on this photo; a trained
    # detector must stay in a sane range while finding real holds.
    assert 10 <= len(result.holds) <= 60
    assert len(result.color_groups) >= 3
    confidences = [hold.confidence for hold in result.holds]
    assert min(confidences) >= 0.25


@pytest.mark.skipif(not ASSETS_DIR.is_dir(), reason="sample assets not present")
def test_detect_on_sample_hangboard_photo(settings: Settings) -> None:
    image_bytes = (ASSETS_DIR / "images.png").read_bytes()
    result = detect_holds(image_bytes, settings)

    assert 5 <= len(result.holds) <= 30
    assert len(result.color_groups) >= 3


@pytest.mark.skipif(not ASSETS_DIR.is_dir(), reason="sample assets not present")
def test_detect_on_sample_avif_photo(settings: Settings) -> None:
    image_bytes = (ASSETS_DIR / "DSC_0546.png").read_bytes()
    result = detect_holds(image_bytes, settings)

    assert result.width == 832
    assert result.height == 555
    assert 10 <= len(result.holds) <= 60


def test_load_palette_missing_file_raises(tmp_path) -> None:
    with pytest.raises(FileNotFoundError):
        load_palette(tmp_path / "missing.json")


def test_nearest_color_name_picks_closest() -> None:
    palette = load_palette(Settings.model_fields["color_palette_path"].default)
    assert nearest_color_name(palette, (50, 100, 210)) == "blue"
    assert nearest_color_name(palette, (220, 50, 47)) == "red"
