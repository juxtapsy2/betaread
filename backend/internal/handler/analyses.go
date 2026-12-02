package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"betaread/backend/internal/domain"
	"betaread/backend/internal/service"
)

// AnalysisService is the analysis dependency required by AnalysisHandler.
// Implemented by *service.Service.
type AnalysisService interface {
	CreateAnalysis(ctx context.Context, uploadID uuid.UUID) (domain.Analysis, error)
	ListAnalyses(ctx context.Context, limit int) ([]domain.Analysis, error)
	GetAnalysisDetail(ctx context.Context, id uuid.UUID) (domain.AnalysisDetail, error)
	GenerateBeta(ctx context.Context, analysisID, groupID uuid.UUID) (domain.Beta, error)
	ConfirmBeta(ctx context.Context, analysisID uuid.UUID, confirmed bool) (domain.Beta, error)
	AddHold(ctx context.Context, analysisID uuid.UUID, bbox service.BBox, groupID uuid.UUID) (domain.Hold, error)
	UpdateHoldGroup(ctx context.Context, analysisID, holdID, groupID uuid.UUID) (domain.Hold, error)
	DeleteHold(ctx context.Context, analysisID, holdID uuid.UUID) error
}

// AnalysisHandler exposes analysis, correction, and Beta endpoints.
type AnalysisHandler struct {
	svc AnalysisService
}

// NewAnalyses constructs an AnalysisHandler.
func NewAnalyses(svc AnalysisService) *AnalysisHandler {
	return &AnalysisHandler{svc: svc}
}

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type analysisSummaryResponse struct {
	ID          uuid.UUID             `json:"id"`
	UploadID    uuid.UUID             `json:"upload_id"`
	Status      domain.AnalysisStatus `json:"status"`
	Error       *string               `json:"error"`
	CreatedAt   time.Time             `json:"created_at"`
	CompletedAt *time.Time            `json:"completed_at"`
}

type bboxResponse struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type colorGroupResponse struct {
	ID        uuid.UUID `json:"id"`
	Position  int       `json:"position"`
	RGB       [3]int    `json:"rgb"`
	Label     string    `json:"label"`
	HoldCount int       `json:"hold_count"`
}

type holdResponse struct {
	ID           uuid.UUID    `json:"id"`
	ColorGroupID *uuid.UUID   `json:"color_group_id"`
	BBox         bboxResponse `json:"bbox"`
	RGB          [3]int       `json:"rgb"`
	Confidence   *float64     `json:"confidence"`
	Source       string       `json:"source"`
	CreatedAt    time.Time    `json:"created_at"`
}

type betaStepResponse struct {
	Position   int       `json:"position"`
	HoldID     uuid.UUID `json:"hold_id"`
	Confidence float64   `json:"confidence"`
}

type betaResponse struct {
	Steps             []betaStepResponse `json:"steps"`
	OverallConfidence float64            `json:"overall_confidence"`
	Notes             []string           `json:"notes"`
	Confirmed         bool               `json:"confirmed"`
}

type analysisDetailResponse struct {
	ID          uuid.UUID             `json:"id"`
	UploadID    uuid.UUID             `json:"upload_id"`
	Status      domain.AnalysisStatus `json:"status"`
	Error       *string               `json:"error"`
	ImageURL    string                `json:"image_url"`
	Width       *int                  `json:"width"`
	Height      *int                  `json:"height"`
	CreatedAt   time.Time             `json:"created_at"`
	CompletedAt *time.Time            `json:"completed_at"`
	ColorGroups []colorGroupResponse  `json:"color_groups"`
	Holds       []holdResponse        `json:"holds"`
	Beta        *betaResponse         `json:"beta"`
}

func summaryResponse(a domain.Analysis) analysisSummaryResponse {
	return analysisSummaryResponse{
		ID:          a.ID,
		UploadID:    a.UploadID,
		Status:      a.Status,
		Error:       a.Error,
		CreatedAt:   a.CreatedAt,
		CompletedAt: a.CompletedAt,
	}
}

// List handles GET /analyses.
func (h *AnalysisHandler) List(c *gin.Context) {
	limit := defaultListLimit
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxListLimit {
			c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
				Code:    "invalid_argument",
				Message: "limit must be an integer between 1 and 100",
			}})
			return
		}
		limit = parsed
	}

	analyses, err := h.svc.ListAnalyses(c.Request.Context(), limit)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	items := make([]analysisSummaryResponse, 0, len(analyses))
	for _, analysis := range analyses {
		items = append(items, summaryResponse(analysis))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type createAnalysisRequest struct {
	UploadID uuid.UUID `json:"upload_id"`
}

// Create handles POST /analyses.
func (h *AnalysisHandler) Create(c *gin.Context) {
	var req createAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "request body must be a JSON object with upload_id",
		}})
		return
	}
	if req.UploadID == uuid.Nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "upload_id is required and must be a valid UUID",
		}})
		return
	}

	analysis, err := h.svc.CreateAnalysis(c.Request.Context(), req.UploadID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, summaryResponse(analysis))
}

// Get handles GET /analyses/{analysisId}.
func (h *AnalysisHandler) Get(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}

	detail, err := h.svc.GetAnalysisDetail(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, detailResponse(detail))
}

func detailResponse(detail domain.AnalysisDetail) analysisDetailResponse {
	groups := make([]colorGroupResponse, 0, len(detail.ColorGroups))
	holdCounts := make(map[uuid.UUID]int, len(detail.ColorGroups))
	for _, hold := range detail.Holds {
		if hold.ColorGroupID != nil {
			holdCounts[*hold.ColorGroupID]++
		}
	}
	for _, group := range detail.ColorGroups {
		groups = append(groups, colorGroupResponse{
			ID:        group.ID,
			Position:  group.Position,
			RGB:       [3]int{group.R, group.G, group.B},
			Label:     group.Label,
			HoldCount: holdCounts[group.ID],
		})
	}

	holds := make([]holdResponse, 0, len(detail.Holds))
	for _, hold := range detail.Holds {
		holds = append(holds, holdResponse{
			ID:           hold.ID,
			ColorGroupID: hold.ColorGroupID,
			BBox:         bboxResponse{X: hold.X, Y: hold.Y, W: hold.W, H: hold.H},
			RGB:          [3]int{hold.R, hold.G, hold.B},
			Confidence:   hold.Confidence,
			Source:       hold.Source,
			CreatedAt:    hold.CreatedAt,
		})
	}

	response := analysisDetailResponse{
		ID:          detail.Analysis.ID,
		UploadID:    detail.Analysis.UploadID,
		Status:      detail.Analysis.Status,
		Error:       detail.Analysis.Error,
		ImageURL:    "/api/v1/uploads/" + detail.Analysis.UploadID.String() + "/image",
		Width:       detail.Analysis.Width,
		Height:      detail.Analysis.Height,
		CreatedAt:   detail.Analysis.CreatedAt,
		CompletedAt: detail.Analysis.CompletedAt,
		ColorGroups: groups,
		Holds:       holds,
	}
	if detail.Beta != nil {
		response.Beta = betaResponseFrom(detail.Beta)
	}
	return response
}

func betaResponseFrom(beta *domain.Beta) *betaResponse {
	steps := make([]betaStepResponse, 0, len(beta.Steps))
	for _, step := range beta.Steps {
		steps = append(steps, betaStepResponse{
			Position:   step.Position,
			HoldID:     step.HoldID,
			Confidence: step.Confidence,
		})
	}
	notes := beta.Notes
	if notes == nil {
		notes = []string{}
	}
	return &betaResponse{
		Steps:             steps,
		OverallConfidence: beta.OverallConfidence,
		Notes:             notes,
		Confirmed:         beta.Confirmed,
	}
}

type colorGroupRequest struct {
	ColorGroupID uuid.UUID `json:"color_group_id"`
}

// GenerateBeta handles POST /analyses/{analysisId}/beta.
func (h *AnalysisHandler) GenerateBeta(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}

	var req colorGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ColorGroupID == uuid.Nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "color_group_id is required and must be a valid UUID",
		}})
		return
	}

	beta, err := h.svc.GenerateBeta(c.Request.Context(), id, req.ColorGroupID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, betaResponseFrom(&beta))
}

type confirmBetaRequest struct {
	Confirmed *bool `json:"confirmed"`
}

// ConfirmBeta handles PATCH /analyses/{analysisId}/beta.
func (h *AnalysisHandler) ConfirmBeta(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}

	var req confirmBetaRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Confirmed == nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "confirmed is required and must be a boolean",
		}})
		return
	}

	beta, err := h.svc.ConfirmBeta(c.Request.Context(), id, *req.Confirmed)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, betaResponseFrom(&beta))
}

type holdInputRequest struct {
	X            float64   `json:"x"`
	Y            float64   `json:"y"`
	W            float64   `json:"w"`
	H            float64   `json:"h"`
	ColorGroupID uuid.UUID `json:"color_group_id"`
}

// AddHold handles POST /analyses/{analysisId}/holds.
func (h *AnalysisHandler) AddHold(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}

	var req holdInputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "request body must be a JSON object with x, y, w, h, color_group_id",
		}})
		return
	}
	if req.ColorGroupID == uuid.Nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "color_group_id is required and must be a valid UUID",
		}})
		return
	}

	hold, err := h.svc.AddHold(c.Request.Context(), id, service.BBox{X: req.X, Y: req.Y, W: req.W, H: req.H}, req.ColorGroupID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, holdResponseFrom(hold))
}

type holdGroupRequest struct {
	ColorGroupID uuid.UUID `json:"color_group_id"`
}

// UpdateHold handles PATCH /analyses/{analysisId}/holds/{holdId}.
func (h *AnalysisHandler) UpdateHold(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}
	holdID, ok := parseUUIDParam(c, "holdId")
	if !ok {
		return
	}

	var req holdGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ColorGroupID == uuid.Nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{
			Code:    "invalid_argument",
			Message: "color_group_id is required and must be a valid UUID",
		}})
		return
	}

	hold, err := h.svc.UpdateHoldGroup(c.Request.Context(), id, holdID, req.ColorGroupID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, holdResponseFrom(hold))
}

// DeleteHold handles DELETE /analyses/{analysisId}/holds/{holdId}.
func (h *AnalysisHandler) DeleteHold(c *gin.Context) {
	id, ok := parseUUIDParam(c, "analysisId")
	if !ok {
		return
	}
	holdID, ok := parseUUIDParam(c, "holdId")
	if !ok {
		return
	}

	if err := h.svc.DeleteHold(c.Request.Context(), id, holdID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func holdResponseFrom(hold domain.Hold) holdResponse {
	return holdResponse{
		ID:           hold.ID,
		ColorGroupID: hold.ColorGroupID,
		BBox:         bboxResponse{X: hold.X, Y: hold.Y, W: hold.W, H: hold.H},
		RGB:          [3]int{hold.R, hold.G, hold.B},
		Confidence:   hold.Confidence,
		Source:       hold.Source,
		CreatedAt:    hold.CreatedAt,
	}
}
