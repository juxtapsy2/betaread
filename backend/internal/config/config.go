package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	HTTPAddr           string
	GinMode            string
	DatabaseURL        string
	CORSAllowedOrigins []string
}

// Load reads configuration from the environment and validates required values.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    getOrDefault("HTTP_ADDR", ":8080"),
		GinMode:     getOrDefault("GIN_MODE", "release"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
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
