"""Runtime configuration for the AI service, loaded from environment variables."""

from pathlib import Path

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Runtime configuration for the AI service, loaded from environment variables."""

    model_config = SettingsConfigDict(env_file=".env", extra="ignore")

    service_name: str = "betaread-ai"
    log_level: str = "info"
    max_image_bytes: int = 10 * 1024 * 1024

    # --- Hold detection model ---------------------------------------------
    # ONNX climbing-hold detector (YOLOv8n fine-tuned on climbing holds).
    hold_model_path: Path = Path("models/hold-detector.onnx")
    # Static input size expected by the exported model.
    hold_model_input_size: int = 2560
    # Minimum detection score kept before non-maximum suppression.
    hold_model_confidence: float = 0.25
    # IoU threshold for non-maximum suppression.
    hold_model_nms_iou: float = 0.45
    # Upper bound on detections returned per image.
    hold_model_max_detections: int = 300

    # --- Color grouping ----------------------------------------------------
    # Maximum RGB distance for merging two holds into the same color group.
    color_group_distance: float = 60.0

    # --- Beta sequence inference ------------------------------------------
    # Distance scale (aspect-corrected normalized units) controlling how
    # quickly per-step confidence decays with hop length.
    beta_distance_scale: float = 0.25

    # --- Domain configuration ---------------------------------------------
    # Basic color names used to label detected color groups.
    color_palette_path: Path = Path("config/colors.json")


settings = Settings()
