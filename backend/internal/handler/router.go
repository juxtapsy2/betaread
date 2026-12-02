package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"betaread/backend/internal/middleware"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

// NewRouter builds the HTTP router with the given health dependency and
// CORS allowlist (empty disables CORS).
func NewRouter(health *HealthHandler, corsAllowedOrigins []string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.RequestID(), middleware.CORS(corsAllowedOrigins))

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health/live", health.Live)
		v1.GET("/health/ready", health.Ready)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, errorResponse{Error: errorBody{
			Code:    "not_found",
			Message: "resource not found",
		}})
	})

	return router
}
