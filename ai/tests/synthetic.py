"""Shared test helpers: synthetic wall images."""

from __future__ import annotations

import cv2
import numpy as np


def synthetic_wall_png(
    width: int = 480,
    height: int = 640,
) -> bytes:
    """Render a gray wall with blue and red hold clusters and encode as PNG.

    Layout (pixel coordinates, origin top-left):
    - blue holds low/mid/high on the left
    - red holds low/mid on the right
    """
    image = np.full((height, width, 3), 128, dtype=np.uint8)

    blue = (210, 100, 50)  # BGR
    red = (47, 50, 220)  # BGR

    for center in [(120, 520), (160, 400), (200, 280)]:
        cv2.circle(image, center, 14, blue, thickness=-1)
    for center in [(340, 540), (360, 420)]:
        cv2.circle(image, center, 14, red, thickness=-1)

    ok, encoded = cv2.imencode(".png", image)
    assert ok, "failed to encode synthetic image"
    return encoded.tobytes()
