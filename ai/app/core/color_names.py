"""Basic color palette used to label detected hold color groups."""

from __future__ import annotations

import json
from functools import lru_cache
from pathlib import Path

from pydantic import BaseModel, Field, model_validator


class PaletteColor(BaseModel):
    name: str = Field(min_length=1)
    rgb: tuple[int, int, int]


class Palette(BaseModel):
    colors: list[PaletteColor] = Field(min_length=1)

    @model_validator(mode="after")
    def _check_rgb(self) -> Palette:
        for color in self.colors:
            if any(channel < 0 or channel > 255 for channel in color.rgb):
                raise ValueError(f"palette color {color.name!r} has RGB out of range")
        return self


def load_palette(path: Path) -> Palette:
    """Load and validate the palette file. Raises on missing/invalid data."""
    try:
        raw = path.read_text(encoding="utf-8")
    except OSError as exc:
        raise FileNotFoundError(f"color palette not found at {path}") from exc
    try:
        data = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise ValueError(f"color palette at {path} is not valid JSON: {exc}") from exc
    return Palette.model_validate(data)


@lru_cache(maxsize=1)
def get_palette(path_str: str) -> Palette:
    """Cached palette access keyed by path string."""
    return load_palette(Path(path_str))


def nearest_color_name(palette: Palette, rgb: tuple[float, float, float]) -> str:
    """Return the palette color name nearest to the given RGB value."""
    best_name = palette.colors[0].name
    best_distance = float("inf")
    for color in palette.colors:
        distance = sum((int(rgb[i]) - color.rgb[i]) ** 2 for i in range(3))
        if distance < best_distance:
            best_distance = distance
            best_name = color.name
    return best_name
