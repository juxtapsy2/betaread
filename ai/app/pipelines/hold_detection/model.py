"""ONNX hold-detector loader and inference.

The detector is a YOLOv8n model fine-tuned on climbing holds, exported to
ONNX. It is loaded once and reused across requests.
"""

from __future__ import annotations

from dataclasses import dataclass
from functools import lru_cache
from pathlib import Path

import cv2
import numpy as np
import onnxruntime as ort


class HoldModelError(RuntimeError):
    """Raised when the hold-detection model cannot be loaded or run."""


@dataclass(frozen=True)
class Detection:
    """One raw detection in original-image pixel coordinates."""

    x1: float
    y1: float
    x2: float
    y2: float
    confidence: float


class HoldDetector:
    """Runs YOLOv8 hold detection on BGR images via ONNX Runtime."""

    def __init__(
        self,
        model_path: Path,
        input_size: int,
        confidence: float,
        nms_iou: float,
        max_detections: int,
    ) -> None:
        if not model_path.is_file():
            raise FileNotFoundError(f"hold detection model not found at {model_path}")
        try:
            self._session = ort.InferenceSession(
                str(model_path), providers=["CPUExecutionProvider"]
            )
        except Exception as exc:  # onnxruntime raises several error types
            raise HoldModelError(f"failed to load hold detection model: {exc}") from exc
        self._input_name = self._session.get_inputs()[0].name
        self._input_size = input_size
        self._confidence = confidence
        self._nms_iou = nms_iou
        self._max_detections = max_detections

    def detect(self, image_bgr: np.ndarray) -> list[Detection]:
        """Detect holds in a BGR image and return boxes sorted by confidence."""
        height, width = image_bgr.shape[:2]
        tensor, scale, pad_x, pad_y = self._letterbox(image_bgr)
        try:
            output = self._session.run(None, {self._input_name: tensor})[0]
        except Exception as exc:
            raise HoldModelError(f"hold detection inference failed: {exc}") from exc
        return self._postprocess(output[0], width, height, scale, pad_x, pad_y)

    def _letterbox(
        self, image_bgr: np.ndarray
    ) -> tuple[np.ndarray, float, int, int]:
        """Resize with aspect ratio preserved and pad to the model input size."""
        size = self._input_size
        height, width = image_bgr.shape[:2]
        scale = size / max(height, width)
        new_h = max(1, int(round(height * scale)))
        new_w = max(1, int(round(width * scale)))
        resized = cv2.resize(image_bgr, (new_w, new_h), interpolation=cv2.INTER_LINEAR)
        pad_x = (size - new_w) // 2
        pad_y = (size - new_h) // 2
        canvas = np.full((size, size, 3), 114, dtype=np.uint8)
        canvas[pad_y : pad_y + new_h, pad_x : pad_x + new_w] = resized
        rgb = cv2.cvtColor(canvas, cv2.COLOR_BGR2RGB).astype(np.float32) / 255.0
        tensor = np.transpose(rgb, (2, 0, 1))[None]
        return tensor, scale, pad_x, pad_y

    def _postprocess(
        self,
        output: np.ndarray,
        width: int,
        height: int,
        scale: float,
        pad_x: int,
        pad_y: int,
    ) -> list[Detection]:
        """Convert raw YOLO predictions into original-image boxes."""
        predictions = output
        boxes = predictions[:4].T
        scores = predictions[4:].T
        if scores.ndim == 1:
            scores = scores[:, None]
        best_scores = scores.max(axis=1)
        keep = best_scores >= self._confidence
        boxes = boxes[keep]
        best_scores = best_scores[keep]
        if boxes.size == 0:
            return []

        xyxy = np.stack(
            [
                boxes[:, 0] - boxes[:, 2] / 2,
                boxes[:, 1] - boxes[:, 3] / 2,
                boxes[:, 0] + boxes[:, 2] / 2,
                boxes[:, 1] + boxes[:, 3] / 2,
            ],
            axis=1,
        )
        indices = cv2.dnn.NMSBoxes(
            xyxy.tolist(),
            best_scores.tolist(),
            self._confidence,
            self._nms_iou,
        )
        if len(indices) == 0:
            return []
        flat = np.asarray(indices).flatten()
        if len(flat) > self._max_detections:
            order = np.argsort(-best_scores[flat])[: self._max_detections]
            flat = flat[order]

        detections: list[Detection] = []
        for index in flat:
            x1, y1, x2, y2 = xyxy[index]
            x1 = (x1 - pad_x) / scale
            y1 = (y1 - pad_y) / scale
            x2 = (x2 - pad_x) / scale
            y2 = (y2 - pad_y) / scale
            x1 = min(max(0.0, float(x1)), float(width))
            x2 = min(max(0.0, float(x2)), float(width))
            y1 = min(max(0.0, float(y1)), float(height))
            y2 = min(max(0.0, float(y2)), float(height))
            if x2 - x1 < 1 or y2 - y1 < 1:
                continue
            detections.append(
                Detection(
                    x1=x1,
                    y1=y1,
                    x2=x2,
                    y2=y2,
                    confidence=float(best_scores[index]),
                )
            )
        detections.sort(key=lambda detection: -detection.confidence)
        return detections


@lru_cache(maxsize=4)
def _load_detector(
    model_path: str,
    input_size: int,
    confidence: float,
    nms_iou: float,
    max_detections: int,
) -> HoldDetector:
    return HoldDetector(
        Path(model_path),
        input_size=input_size,
        confidence=confidence,
        nms_iou=nms_iou,
        max_detections=max_detections,
    )


def get_detector(settings) -> HoldDetector:
    """Return the cached detector for the configured model."""
    return _load_detector(
        str(settings.hold_model_path),
        settings.hold_model_input_size,
        settings.hold_model_confidence,
        settings.hold_model_nms_iou,
        settings.hold_model_max_detections,
    )
