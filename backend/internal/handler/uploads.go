package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"betaread/backend/internal/domain"
	"betaread/backend/internal/service"
)

// UploadService is the upload dependency required by UploadHandler.
// Implemented by *service.Service.
type UploadService interface {
	CreateUpload(ctx context.Context, data []byte) (domain.Upload, error)
	GetUploadImage(ctx context.Context, id uuid.UUID) (domain.Upload, io.ReadCloser, error)
}

// UploadHandler exposes wall image upload endpoints.
type UploadHandler struct {
	svc      UploadService
	maxBytes int64
}

// NewUploads constructs an UploadHandler. maxBytes caps the request body.
func NewUploads(svc UploadService, maxBytes int64) *UploadHandler {
	return &UploadHandler{svc: svc, maxBytes: maxBytes}
}

type uploadResponse struct {
	ID          uuid.UUID `json:"id"`
	ContentType string    `json:"content_type"`
	ByteSize    int64     `json:"byte_size"`
}

// Create handles POST /uploads (multipart field "image").
func (h *UploadHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBytes)

	file, _, err := c.Request.FormFile("image")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.JSON(http.StatusRequestEntityTooLarge, errorResponse{Error: errorBody{
				Code:    "payload_too_large",
				Message: fmt.Sprintf("image exceeds %d bytes", h.maxBytes),
			}})
			return
		}
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: `multipart form field "image" is required`,
		}})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.JSON(http.StatusRequestEntityTooLarge, errorResponse{Error: errorBody{
				Code:    "payload_too_large",
				Message: fmt.Sprintf("image exceeds %d bytes", h.maxBytes),
			}})
			return
		}
		writeServiceError(c, err)
		return
	}

	upload, err := h.svc.CreateUpload(c.Request.Context(), data)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, uploadResponse{
		ID:          upload.ID,
		ContentType: upload.ContentType,
		ByteSize:    upload.ByteSize,
	})
}

// GetImage handles GET /uploads/{uploadId}/image.
func (h *UploadHandler) GetImage(c *gin.Context) {
	id, ok := parseUUIDParam(c, "uploadId")
	if !ok {
		return
	}

	upload, reader, err := h.svc.GetUploadImage(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	defer reader.Close()

	c.Header("Content-Type", upload.ContentType)
	c.Header("Cache-Control", "private, max-age=3600")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, reader); err != nil {
		c.Error(fmt.Errorf("stream image: %w", err)) //nolint:errcheck // response already streaming
	}
}

// parseUUIDParam parses a UUID path parameter, responding 400 on failure.
func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: fmt.Sprintf("%s must be a valid UUID", name),
		}})
		return uuid.Nil, false
	}
	return id, true
}

// writeServiceError maps service sentinel errors to API error responses.
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: errorBody{
			Code:    "not_found",
			Message: sentinelMessage(err, service.ErrNotFound),
		}})
	case errors.Is(err, service.ErrConflict):
		c.JSON(http.StatusConflict, errorResponse{Error: errorBody{
			Code:    "conflict",
			Message: sentinelMessage(err, service.ErrConflict),
		}})
	case errors.Is(err, service.ErrInvalid):
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: sentinelMessage(err, service.ErrInvalid),
		}})
	case errors.Is(err, service.ErrTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, errorResponse{Error: errorBody{
			Code:    "payload_too_large",
			Message: sentinelMessage(err, service.ErrTooLarge),
		}})
	default:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse{Error: errorBody{
			Code:    "internal",
			Message: "internal server error",
		}})
	}
}

// sentinelMessage returns the human-readable part of a wrapped sentinel
// error, falling back to the sentinel text.
func sentinelMessage(err, sentinel error) string {
	msg := trimPrefixOnce(err.Error(), sentinel.Error())
	msg = trimPrefixOnce(msg, ": ")
	if msg == "" {
		return sentinel.Error()
	}
	return msg
}

func trimPrefixOnce(s, prefix string) string {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}
