package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Pinger is the dependency required by health handlers. Implemented by
// *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler exposes liveness and readiness endpoints.
type HealthHandler struct {
	pinger  Pinger
	version string
}

// NewHealth constructs a HealthHandler.
func NewHealth(pinger Pinger, version string) *HealthHandler {
	return &HealthHandler{pinger: pinger, version: version}
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// Live reports process liveness. It does not depend on downstream services.
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, healthResponse{Status: "ok", Version: h.version})
}

// Ready reports readiness. It returns 503 when the database is unreachable.
func (h *HealthHandler) Ready(c *gin.Context) {
	if err := h.pinger.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, healthResponse{Status: "unavailable"})
		return
	}
	c.JSON(http.StatusOK, healthResponse{Status: "ready", Version: h.version})
}
