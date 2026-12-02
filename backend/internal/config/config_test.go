package config

import "testing"
import "time"

// setValidEnv sets DATABASE_URL plus the storage/AI variables required by
// Load so tests only vary the setting under examination.
func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("STORAGE_ENDPOINT", "localhost:9000")
	t.Setenv("STORAGE_ACCESS_KEY", "minioadmin")
	t.Setenv("STORAGE_SECRET_KEY", "minioadmin")
	t.Setenv("STORAGE_BUCKET", "betaread")
	t.Setenv("STORAGE_USE_SSL", "")
	t.Setenv("AI_SERVICE_URL", "http://ai:8000")
	t.Setenv("UPLOAD_MAX_BYTES", "")
	t.Setenv("ANALYSIS_TIMEOUT_SECONDS", "")
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoadRequiresStorageConfig(t *testing.T) {
	for _, key := range []string{"STORAGE_ENDPOINT", "STORAGE_ACCESS_KEY", "STORAGE_SECRET_KEY", "STORAGE_BUCKET"} {
		t.Run(key, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(key, "")

			if _, err := Load(); err == nil {
				t.Fatalf("expected error when %s is missing", key)
			}
		})
	}
}

func TestLoadRequiresAIServiceURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("AI_SERVICE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when AI_SERVICE_URL is missing")
	}
}

func TestLoadRejectsInvalidAIServiceURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("AI_SERVICE_URL", "not a url")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid AI_SERVICE_URL")
	}
}

func TestLoadRejectsInvalidStorageUseSSL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("STORAGE_USE_SSL", "sometimes")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid STORAGE_USE_SSL")
	}
}

func TestLoadRejectsInvalidUploadMaxBytes(t *testing.T) {
	setValidEnv(t)
	t.Setenv("UPLOAD_MAX_BYTES", "0")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-positive UPLOAD_MAX_BYTES")
	}
}

func TestLoadRejectsInvalidAnalysisTimeout(t *testing.T) {
	setValidEnv(t)
	t.Setenv("ANALYSIS_TIMEOUT_SECONDS", "abc")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid ANALYSIS_TIMEOUT_SECONDS")
	}
}

func TestLoadRejectsInvalidGinMode(t *testing.T) {
	setValidEnv(t)
	t.Setenv("GIN_MODE", "verbose")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid GIN_MODE")
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	setValidEnv(t)
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("GIN_MODE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, ":8080")
	}
	if cfg.GinMode != "release" {
		t.Errorf("GinMode = %q, want %q", cfg.GinMode, "release")
	}
	if cfg.StorageUseSSL {
		t.Error("StorageUseSSL = true, want false")
	}
	if cfg.UploadMaxBytes != 10*1024*1024 {
		t.Errorf("UploadMaxBytes = %d, want %d", cfg.UploadMaxBytes, 10*1024*1024)
	}
	if cfg.AnalysisTimeout != 120*time.Second {
		t.Errorf("AnalysisTimeout = %v, want 120s", cfg.AnalysisTimeout)
	}
}

func TestLoadReadsOverrides(t *testing.T) {
	setValidEnv(t)
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("GIN_MODE", "debug")
	t.Setenv("STORAGE_USE_SSL", "true")
	t.Setenv("UPLOAD_MAX_BYTES", "2097152")
	t.Setenv("ANALYSIS_TIMEOUT_SECONDS", "30")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, ":9090")
	}
	if cfg.GinMode != "debug" {
		t.Errorf("GinMode = %q, want %q", cfg.GinMode, "debug")
	}
	if !cfg.StorageUseSSL {
		t.Error("StorageUseSSL = false, want true")
	}
	if cfg.UploadMaxBytes != 2097152 {
		t.Errorf("UploadMaxBytes = %d, want 2097152", cfg.UploadMaxBytes)
	}
	if cfg.AnalysisTimeout != 30*time.Second {
		t.Errorf("AnalysisTimeout = %v, want 30s", cfg.AnalysisTimeout)
	}
}

func TestLoadCORSDefaultDisabled(t *testing.T) {
	setValidEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.CORSAllowedOrigins) != 0 {
		t.Errorf("CORSAllowedOrigins = %v, want empty", cfg.CORSAllowedOrigins)
	}
}

func TestLoadCORSOriginList(t *testing.T) {
	setValidEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:8081, https://app.example.com/")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := []string{"http://localhost:8081", "https://app.example.com"}
	if len(cfg.CORSAllowedOrigins) != len(want) {
		t.Fatalf("CORSAllowedOrigins = %v, want %v", cfg.CORSAllowedOrigins, want)
	}
	for i := range want {
		if cfg.CORSAllowedOrigins[i] != want[i] {
			t.Errorf("CORSAllowedOrigins[%d] = %q, want %q", i, cfg.CORSAllowedOrigins[i], want[i])
		}
	}
}

func TestLoadCORSRejectsInvalidOrigin(t *testing.T) {
	setValidEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "not-a-url")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid CORS_ALLOWED_ORIGINS entry")
	}
}

func TestLoadCORSRejectsNonHTTPOrigin(t *testing.T) {
	setValidEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "ftp://example.com")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-http CORS_ALLOWED_ORIGINS entry")
	}
}
