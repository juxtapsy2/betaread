package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	HTTPAddr           string
	GinMode            string
	DatabaseURL        string
	CORSAllowedOrigins []string

	StorageEndpoint  string
	StorageAccessKey string
	StorageSecretKey string
	StorageBucket    string
	StorageUseSSL    bool

	AIServiceURL string

	UploadMaxBytes  int64
	AnalysisTimeout time.Duration
}

// Load reads configuration from the environment and validates required values.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    getOrDefault("HTTP_ADDR", ":8080"),
		GinMode:     getOrDefault("GIN_MODE", "release"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),

		StorageEndpoint:  strings.TrimSpace(os.Getenv("STORAGE_ENDPOINT")),
		StorageAccessKey: strings.TrimSpace(os.Getenv("STORAGE_ACCESS_KEY")),
		StorageSecretKey: strings.TrimSpace(os.Getenv("STORAGE_SECRET_KEY")),
		StorageBucket:    strings.TrimSpace(os.Getenv("STORAGE_BUCKET")),

		AIServiceURL: strings.TrimSpace(os.Getenv("AI_SERVICE_URL")),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: DATABASE_URL is required")
	}

	switch cfg.GinMode {
	case "debug", "release", "test":
	default:
		return Config{}, fmt.Errorf("config: GIN_MODE must be one of debug, release, test; got %q", cfg.GinMode)
	}

	origins, err := parseCORSOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if err != nil {
		return Config{}, err
	}
	cfg.CORSAllowedOrigins = origins

	if cfg.StorageEndpoint == "" {
		return Config{}, fmt.Errorf("config: STORAGE_ENDPOINT is required")
	}
	if cfg.StorageAccessKey == "" {
		return Config{}, fmt.Errorf("config: STORAGE_ACCESS_KEY is required")
	}
	if cfg.StorageSecretKey == "" {
		return Config{}, fmt.Errorf("config: STORAGE_SECRET_KEY is required")
	}
	if cfg.StorageBucket == "" {
		return Config{}, fmt.Errorf("config: STORAGE_BUCKET is required")
	}

	useSSL, err := strconv.ParseBool(getOrDefault("STORAGE_USE_SSL", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("config: STORAGE_USE_SSL must be true or false: %w", err)
	}
	cfg.StorageUseSSL = useSSL

	if cfg.AIServiceURL == "" {
		return Config{}, fmt.Errorf("config: AI_SERVICE_URL is required")
	}
	if _, err := url.ParseRequestURI(cfg.AIServiceURL); err != nil {
		return Config{}, fmt.Errorf("config: AI_SERVICE_URL must be a valid URL: %w", err)
	}

	maxBytes, err := strconv.ParseInt(getOrDefault("UPLOAD_MAX_BYTES", "10485760"), 10, 64)
	if err != nil || maxBytes <= 0 {
		return Config{}, fmt.Errorf("config: UPLOAD_MAX_BYTES must be a positive integer")
	}
	cfg.UploadMaxBytes = maxBytes

	timeoutSeconds, err := strconv.ParseInt(getOrDefault("ANALYSIS_TIMEOUT_SECONDS", "120"), 10, 64)
	if err != nil || timeoutSeconds <= 0 {
		return Config{}, fmt.Errorf("config: ANALYSIS_TIMEOUT_SECONDS must be a positive integer")
	}
	cfg.AnalysisTimeout = time.Duration(timeoutSeconds) * time.Second

	return cfg, nil
}

// parseCORSOrigins parses a comma-separated list of http(s) origins.
// An empty value means CORS is disabled (no origins allowed).
func parseCORSOrigins(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}

		u, err := url.Parse(entry)
		if err != nil {
			return nil, fmt.Errorf("config: invalid CORS_ALLOWED_ORIGINS entry %q: %w", entry, err)
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("config: invalid CORS_ALLOWED_ORIGINS entry %q: must be an http(s) origin like https://example.com", entry)
		}

		origins = append(origins, strings.TrimRight(entry, "/"))
	}

	return origins, nil
}

func getOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
