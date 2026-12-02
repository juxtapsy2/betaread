package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"betaread/backend/internal/ai"
	"betaread/backend/internal/config"
	"betaread/backend/internal/handler"
	"betaread/backend/internal/migrate"
	"betaread/backend/internal/repository"
	"betaread/backend/internal/service"
	"betaread/backend/internal/storage"
)

// version is injected at build time via -ldflags.
var version = "dev"

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("backend stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := migrate.Up(ctx, pool); err != nil {
		return err
	}
	slog.Info("migrations up to date")

	objects, err := storage.New(cfg.StorageEndpoint, cfg.StorageAccessKey, cfg.StorageSecretKey, cfg.StorageBucket, cfg.StorageUseSSL)
	if err != nil {
		return err
	}

	aiClient := ai.NewClient(cfg.AIServiceURL, cfg.AnalysisTimeout)
	analysisService := service.New(pool, objects, aiClient, cfg.UploadMaxBytes, cfg.AnalysisTimeout)

	gin.SetMode(cfg.GinMode)
	router := handler.NewRouter(
		handler.NewHealth(pool, version),
		handler.NewUploads(analysisService, cfg.UploadMaxBytes),
		handler.NewAnalyses(analysisService),
		cfg.CORSAllowedOrigins,
	)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("http server listening", "addr", cfg.HTTPAddr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
