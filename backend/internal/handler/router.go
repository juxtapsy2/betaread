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

// NewRouter builds the HTTP router with the given handlers and CORS
// allowlist (empty disables CORS).
func NewRouter(health *HealthHandler, uploads *UploadHandler, analyses *AnalysisHandler, corsAllowedOrigins []string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.RequestID(), middleware.CORS(corsAllowedOrigins))

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health/live", health.Live)
		v1.GET("/health/ready", health.Ready)

		v1.POST("/uploads", uploads.Create)
		v1.GET("/uploads/:uploadId/image", uploads.GetImage)

		v1.GET("/analyses", analyses.List)
		v1.POST("/analyses", analyses.Create)
		v1.GET("/analyses/:analysisId", analyses.Get)
		v1.POST("/analyses/:analysisId/beta", analyses.GenerateBeta)
		v1.PATCH("/analyses/:analysisId/beta", analyses.ConfirmBeta)
		v1.POST("/analyses/:analysisId/holds", analyses.AddHold)
		v1.PATCH("/analyses/:analysisId/holds/:holdId", analyses.UpdateHold)
		v1.DELETE("/analyses/:analysisId/holds/:holdId", analyses.DeleteHold)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, errorResponse{Error: errorBody{
			Code:    "not_found",
			Message: "resource not found",
		}})
	})

	return router
}
