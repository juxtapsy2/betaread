from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Runtime configuration for the AI service, loaded from environment variables."""

    model_config = SettingsConfigDict(env_file=".env", extra="ignore")

    service_name: str = "betaread-ai"
    log_level: str = "info"
    max_image_bytes: int = 10 * 1024 * 1024


settings = Settings()
