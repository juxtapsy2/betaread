// Package domain holds the backend's internal data model. These types are
// never serialized directly as API responses; handlers map them to response
// DTOs defined by the OpenAPI contract.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// AnalysisStatus is the lifecycle state of an analysis job.
type AnalysisStatus string

const (
	AnalysisStatusPending    AnalysisStatus = "pending"
	AnalysisStatusProcessing AnalysisStatus = "processing"
	AnalysisStatusCompleted  AnalysisStatus = "completed"
	AnalysisStatusFailed     AnalysisStatus = "failed"
)

// Hold sources distinguish AI-detected holds from user corrections.
const (
	HoldSourceAI   = "ai"
	HoldSourceUser = "user"
)

// Upload is a stored wall image.
type Upload struct {
	ID          uuid.UUID
	ContentType string
	ByteSize    int64
	StorageKey  string
	CreatedAt   time.Time
}

// Analysis is a hold-detection job over one uploaded image.
type Analysis struct {
	ID          uuid.UUID
	UploadID    uuid.UUID
	Status      AnalysisStatus
	Error       *string
	Width       *int
	Height      *int
	CreatedAt   time.Time
	CompletedAt *time.Time
}

// ColorGroup is a detected hold color cluster with its display order.
type ColorGroup struct {
	ID         uuid.UUID
	AnalysisID uuid.UUID
	Position   int
	R, G, B    int
	Label      string
}

// Hold is a detected or user-added hold. Coordinates are normalized to the
// original image (top-left origin).
type Hold struct {
	ID           uuid.UUID
	AnalysisID   uuid.UUID
	ColorGroupID *uuid.UUID
	X, Y, W, H   float64
	R, G, B      int
	Confidence   *float64
	Source       string
	CreatedAt    time.Time
}

// BetaStep is one step of a suggested sequence.
type BetaStep struct {
	Position   int
	HoldID     uuid.UUID
	Confidence float64
}

// Beta is a heuristic suggested sequence for one analysis. It is a
// suggestion with explicit uncertainty, not verified movement analysis.
type Beta struct {
	ID                uuid.UUID
	AnalysisID        uuid.UUID
	OverallConfidence float64
	Notes             []string
	Confirmed         bool
	Steps             []BetaStep
	CreatedAt         time.Time
}

// AnalysisDetail is an analysis with its detected holds and latest Beta.
type AnalysisDetail struct {
	Analysis    Analysis
	ColorGroups []ColorGroup
	Holds       []Hold
	Beta        *Beta
}
