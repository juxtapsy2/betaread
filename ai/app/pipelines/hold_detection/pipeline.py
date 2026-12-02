"""Hold detection pipeline: model inference, color extraction, grouping.

Detection reuses a trained YOLOv8 hold detector (ONNX); this module owns
decoding, per-hold color extraction, and route color grouping. Model
results are potentially uncertain; consumers must allow user correction.
"""

from __future__ import annotations

import io
import math

import cv2
import numpy as np
from PIL import Image

import pillow_avif  # noqa: F401  # registers the AVIF decoder with Pillow

from app.core.color_names import get_palette, nearest_color_name
from app.core.config import Settings
from app.pipelines.hold_detection.model import Detection, get_detector
from app.schemas.analysis import DetectedColorGroup, DetectedHold, DetectionResponse


class ImageDecodeError(ValueError):
    """Raised when input bytes cannot be decoded as an image."""


def detect_holds(image_bytes: bytes, settings: Settings) -> DetectionResponse:
    """Run the full detection pipeline over encoded image bytes."""
    image = _decode(image_bytes)
    original_height, original_width = image.shape[:2]

    detector = get_detector(settings)
    detections = detector.detect(image)

    detected: list[tuple[tuple[int, int, int], DetectedHold]] = []
    for detection in detections:
        rgb = _box_mean_rgb(image, detection)
        hold = DetectedHold(
            x=_clamp_unit(detection.x1 / original_width),
            y=_clamp_unit(detection.y1 / original_height),
            w=min(1.0, max(0.0, (detection.x2 - detection.x1) / original_width)),
            h=min(1.0, max(0.0, (detection.y2 - detection.y1) / original_height)),
            rgb=rgb,
            confidence=round(_clamp_unit(detection.confidence), 4),
            color_position=0,  # assigned during grouping
        )
        if hold.w <= 0 or hold.h <= 0:
            continue
        detected.append((rgb, hold))

    palette = get_palette(str(settings.color_palette_path))
    groups, holds = _group_by_color(detected, palette, settings.color_group_distance)

    return DetectionResponse(
        width=original_width,
        height=original_height,
        color_groups=groups,
        holds=holds,
    )


def _decode(image_bytes: bytes) -> np.ndarray:
    """Decode image bytes to a BGR array (JPEG, PNG, WebP via OpenCV; AVIF via Pillow)."""
    if not image_bytes:
        raise ImageDecodeError("image is empty")
    buffer = np.frombuffer(image_bytes, dtype=np.uint8)
    image = cv2.imdecode(buffer, cv2.IMREAD_COLOR)
    if image is not None:
        return image
    try:
        pil_image = Image.open(io.BytesIO(image_bytes))
        pil_image.load()
        rgb = np.asarray(pil_image.convert("RGB"))
    except Exception as exc:
        raise ImageDecodeError(
            "image could not be decoded (accepted: JPEG, PNG, WebP, AVIF)"
        ) from exc
    return cv2.cvtColor(rgb, cv2.COLOR_RGB2BGR)


def _box_mean_rgb(image: np.ndarray, detection: Detection) -> tuple[int, int, int]:
    """Mean RGB of the inner region of a detection box.

    The inner 80% avoids picking up wall pixels along the box border.
    """
    height, width = image.shape[:2]
    box_w = detection.x2 - detection.x1
    box_h = detection.y2 - detection.y1
    inset_x = box_w * 0.1
    inset_y = box_h * 0.1
    x1 = int(min(max(0.0, detection.x1 + inset_x), width - 1))
    x2 = int(min(max(x1 + 1.0, detection.x2 - inset_x), width))
    y1 = int(min(max(0.0, detection.y1 + inset_y), height - 1))
    y2 = int(min(max(y1 + 1.0, detection.y2 - inset_y), height))
    mean_bgr = image[y1:y2, x1:x2].reshape(-1, 3).mean(axis=0)
    return (int(mean_bgr[2]), int(mean_bgr[1]), int(mean_bgr[0]))


def _group_by_color(
    detected: list[tuple[tuple[int, int, int], DetectedHold]],
    palette,  # Palette
    max_distance: float,
) -> tuple[list[DetectedColorGroup], list[DetectedHold]]:
    """Greedy RGB grouping: a hold joins the first group within distance."""
    group_centers: list[list[float]] = []
    group_members: list[list[tuple[tuple[int, int, int], DetectedHold]]] = []

    for entry in detected:
        rgb, _ = entry
        assigned = False
        for index, center in enumerate(group_centers):
            distance = math.sqrt(sum((rgb[i] - center[i]) ** 2 for i in range(3)))
            if distance <= max_distance:
                members = group_members[index]
                count = len(members)
                group_centers[index] = [
                    (center[i] * count + rgb[i]) / (count + 1) for i in range(3)
                ]
                members.append(entry)
                assigned = True
                break
        if not assigned:
            group_centers.append([float(channel) for channel in rgb])
            group_members.append([entry])

    # Order groups by size (largest first) for a stable, meaningful display order.
    order = sorted(range(len(group_members)), key=lambda i: (-len(group_members[i]), group_centers[i]))

    groups: list[DetectedColorGroup] = []
    holds: list[DetectedHold] = []
    for position, group_index in enumerate(order):
        center = group_centers[group_index]
        rgb = (int(round(center[0])), int(round(center[1])), int(round(center[2])))
        groups.append(
            DetectedColorGroup(
                position=position,
                rgb=rgb,
                label=nearest_color_name(palette, rgb),
            )
        )
        for _, hold in group_members[group_index]:
            holds.append(hold.model_copy(update={"color_position": position}))

    return groups, holds


def _clamp_unit(value: float) -> float:
    return max(0.0, min(1.0, value))
