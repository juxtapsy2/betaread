// Package service holds the backend business logic: upload management,
// analysis orchestration, hold corrections, and Beta suggestions.
package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"betaread/backend/internal/ai"
	"betaread/backend/internal/domain"
	"betaread/backend/internal/repository"
)

// Sentinel errors mapped to API error responses by handlers.
var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid request")
	ErrTooLarge = errors.New("payload too large")
)

// analysisFailedMessage is the sanitized user-facing failure text; details
// are logged server-side only.
const analysisFailedMessage = "hold detection failed"

// allowedImageTypes maps accepted image media types to object key suffixes.
// These match the formats documented in the OpenAPI contract.
var allowedImageTypes = map[string]string{
	"image/avif": ".avif",
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// ObjectStore is the object storage dependency. Implemented by
// *storage.Store.
type ObjectStore interface {
	Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

// AIClient is the AI service dependency. Implemented by *ai.Client.
type AIClient interface {
	DetectHolds(ctx context.Context, image io.Reader, contentType string) (ai.DetectionResult, error)
	BetaSequence(ctx context.Context, holds []ai.SequenceHold, width, height int) (ai.SequenceResult, error)
}

// Service coordinates uploads, analysis jobs, corrections, and Beta
// generation.
type Service struct {
	pool            *pgxpool.Pool
	objects         ObjectStore
	ai              AIClient
	uploadMaxBytes  int64
	analysisTimeout time.Duration
}

// New constructs a Service.
func New(pool *pgxpool.Pool, objects ObjectStore, client AIClient, uploadMaxBytes int64, analysisTimeout time.Duration) *Service {
	return &Service{
		pool:            pool,
		objects:         objects,
		ai:              client,
		uploadMaxBytes:  uploadMaxBytes,
		analysisTimeout: analysisTimeout,
	}
}

// CreateUpload validates an image, stores it in object storage, and records
// the upload. The image bytes are sniffed; the declared content type is not
// trusted.
func (s *Service) CreateUpload(ctx context.Context, data []byte) (domain.Upload, error) {
	if len(data) == 0 {
		return domain.Upload{}, fmt.Errorf("%w: image is required", ErrInvalid)
	}
	if int64(len(data)) > s.uploadMaxBytes {
		return domain.Upload{}, fmt.Errorf("%w: image exceeds %d bytes", ErrTooLarge, s.uploadMaxBytes)
	}

	mediaType, ok := sniffImageType(data)
	if !ok {
		return domain.Upload{}, fmt.Errorf("%w: unsupported image type; accepted: JPEG, PNG, WebP", ErrInvalid)
	}

	key := fmt.Sprintf("uploads/%s%s", uuid.NewString(), allowedImageTypes[mediaType])
	if err := s.objects.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mediaType); err != nil {
		return domain.Upload{}, fmt.Errorf("store image: %w", err)
	}

	upload, err := repository.CreateUpload(ctx, s.pool, mediaType, int64(len(data)), key)
	if err != nil {
		slog.Warn("upload stored but record insert failed; object may be orphaned", "key", key, "error", err)
		return domain.Upload{}, fmt.Errorf("record upload: %w", err)
	}
	return upload, nil
}

// GetUploadImage returns the upload record and a reader over its stored
// image. The caller must close the reader.
func (s *Service) GetUploadImage(ctx context.Context, id uuid.UUID) (domain.Upload, io.ReadCloser, error) {
	upload, err := repository.GetUpload(ctx, s.pool, id)
	if err != nil {
		return domain.Upload{}, nil, mapNotFound(err)
	}
	reader, err := s.objects.Get(ctx, upload.StorageKey)
	if err != nil {
		return domain.Upload{}, nil, fmt.Errorf("read image: %w", err)
	}
	return upload, reader, nil
}

// CreateAnalysis schedules hold detection for an upload and returns the
// pending job.
func (s *Service) CreateAnalysis(ctx context.Context, uploadID uuid.UUID) (domain.Analysis, error) {
	if _, err := repository.GetUpload(ctx, s.pool, uploadID); err != nil {
		return domain.Analysis{}, mapNotFound(err)
	}

	analysis, err := repository.CreateAnalysis(ctx, s.pool, uploadID)
	if err != nil {
		return domain.Analysis{}, fmt.Errorf("create analysis: %w", err)
	}

	s.scheduleAnalysis(analysis.ID)
	return analysis, nil
}

// scheduleAnalysis runs detection in the background so the HTTP request is
// not tied to job duration.
func (s *Service) scheduleAnalysis(id uuid.UUID) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.analysisTimeout)
		defer cancel()
		s.processAnalysis(ctx, id)
	}()
}

// processAnalysis drives one detection job from pending to completed or
// failed. It is idempotent: only a pending row can be claimed.
func (s *Service) processAnalysis(ctx context.Context, id uuid.UUID) {
	claimed, err := repository.MarkProcessing(ctx, s.pool, id)
	if err != nil {
		slog.Error("claim analysis", "analysis_id", id, "error", err)
		return
	}
	if !claimed {
		return
	}

	fail := func(cause error) {
		slog.Error("analysis failed", "analysis_id", id, "error", cause)
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := repository.FailAnalysis(fctx, s.pool, id, analysisFailedMessage); err != nil {
			slog.Error("record analysis failure", "analysis_id", id, "error", err)
		}
	}

	analysis, err := repository.GetAnalysis(ctx, s.pool, id)
	if err != nil {
		fail(err)
		return
	}
	upload, err := repository.GetUpload(ctx, s.pool, analysis.UploadID)
	if err != nil {
		fail(err)
		return
	}

	reader, err := s.objects.Get(ctx, upload.StorageKey)
	if err != nil {
		fail(fmt.Errorf("read image: %w", err))
		return
	}
	result, err := s.ai.DetectHolds(ctx, reader, upload.ContentType)
	_ = reader.Close()
	if err != nil {
		fail(err)
		return
	}

	groups, holds, err := mapDetection(id, result)
	if err != nil {
		fail(err)
		return
	}

	if err := repository.CompleteAnalysis(ctx, s.pool, id, result.Width, result.Height, groups, holds); err != nil {
		fail(err)
		return
	}
	slog.Info("analysis completed", "analysis_id", id, "holds", len(holds), "color_groups", len(groups))
}

// GetAnalysisDetail returns an analysis with color groups, holds, and the
// current Beta (nil when none exists).
func (s *Service) GetAnalysisDetail(ctx context.Context, id uuid.UUID) (domain.AnalysisDetail, error) {
	analysis, err := repository.GetAnalysis(ctx, s.pool, id)
	if err != nil {
		return domain.AnalysisDetail{}, mapNotFound(err)
	}

	groups, err := repository.GetColorGroups(ctx, s.pool, id)
	if err != nil {
		return domain.AnalysisDetail{}, fmt.Errorf("load color groups: %w", err)
	}
	holds, err := repository.GetHolds(ctx, s.pool, id)
	if err != nil {
		return domain.AnalysisDetail{}, fmt.Errorf("load holds: %w", err)
	}

	beta, err := repository.GetBeta(ctx, s.pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		beta = domain.Beta{}
		err = nil
	}
	if err != nil {
		return domain.AnalysisDetail{}, fmt.Errorf("load beta: %w", err)
	}

	detail := domain.AnalysisDetail{
		Analysis:    analysis,
		ColorGroups: groups,
		Holds:       holds,
	}
	if beta.ID != uuid.Nil {
		detail.Beta = &beta
	}
	return detail, nil
}

// ListAnalyses returns recent analysis summaries, newest first.
func (s *Service) ListAnalyses(ctx context.Context, limit int) ([]domain.Analysis, error) {
	analyses, err := repository.ListAnalyses(ctx, s.pool, limit)
	if err != nil {
		return nil, fmt.Errorf("list analyses: %w", err)
	}
	return analyses, nil
}

// GenerateBeta infers a suggested sequence for the holds in a color group
// and replaces any previous Beta for the analysis.
func (s *Service) GenerateBeta(ctx context.Context, analysisID, groupID uuid.UUID) (domain.Beta, error) {
	analysis, err := repository.GetAnalysis(ctx, s.pool, analysisID)
	if err != nil {
		return domain.Beta{}, mapNotFound(err)
	}
	if analysis.Status != domain.AnalysisStatusCompleted {
		return domain.Beta{}, fmt.Errorf("%w: analysis is not completed", ErrConflict)
	}

	if _, err := repository.GetColorGroup(ctx, s.pool, analysisID, groupID); err != nil {
		return domain.Beta{}, mapNotFound(err)
	}

	holds, err := repository.GetHoldsInGroup(ctx, s.pool, analysisID, groupID)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("load holds: %w", err)
	}
	if len(holds) == 0 {
		return domain.Beta{}, fmt.Errorf("%w: color group has no holds", ErrInvalid)
	}

	seqHolds := make([]ai.SequenceHold, len(holds))
	for i, hold := range holds {
		seqHolds[i] = ai.SequenceHold{Index: i, X: hold.X, Y: hold.Y, W: hold.W, H: hold.H}
	}

	width, height := 0, 0
	if analysis.Width != nil {
		width = *analysis.Width
	}
	if analysis.Height != nil {
		height = *analysis.Height
	}

	result, err := s.ai.BetaSequence(ctx, seqHolds, width, height)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("beta sequence: %w", err)
	}

	steps, err := mapSequenceSteps(holds, result.Steps)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("beta sequence: %w", err)
	}

	beta := domain.Beta{
		ID:                uuid.New(),
		AnalysisID:        analysisID,
		OverallConfidence: clampUnit(result.OverallConfidence),
		Notes:             result.Notes,
		Steps:             steps,
	}
	if beta.Notes == nil {
		beta.Notes = []string{}
	}

	if err := repository.ReplaceBeta(ctx, s.pool, beta); err != nil {
		return domain.Beta{}, fmt.Errorf("save beta: %w", err)
	}
	return beta, nil
}

// ConfirmBeta sets the confirmation flag of the current Beta and returns it.
func (s *Service) ConfirmBeta(ctx context.Context, analysisID uuid.UUID, confirmed bool) (domain.Beta, error) {
	if _, err := repository.GetAnalysis(ctx, s.pool, analysisID); err != nil {
		return domain.Beta{}, mapNotFound(err)
	}
	ok, err := repository.SetBetaConfirmed(ctx, s.pool, analysisID, confirmed)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("confirm beta: %w", err)
	}
	if !ok {
		return domain.Beta{}, fmt.Errorf("%w: no beta exists for this analysis", ErrConflict)
	}
	beta, err := repository.GetBeta(ctx, s.pool, analysisID)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("load beta: %w", err)
	}
	return beta, nil
}

// AddHold records a user-added hold and invalidates any existing Beta.
func (s *Service) AddHold(ctx context.Context, analysisID uuid.UUID, bbox BBox, groupID uuid.UUID) (domain.Hold, error) {
	if err := s.requireCompleted(ctx, analysisID); err != nil {
		return domain.Hold{}, err
	}
	if err := bbox.Validate(); err != nil {
		return domain.Hold{}, err
	}
	group, err := repository.GetColorGroup(ctx, s.pool, analysisID, groupID)
	if err != nil {
		return domain.Hold{}, mapNotFound(err)
	}

	hold := domain.Hold{
		ID:           uuid.New(),
		AnalysisID:   analysisID,
		ColorGroupID: &groupID,
		X:            bbox.X,
		Y:            bbox.Y,
		W:            bbox.W,
		H:            bbox.H,
		R:            group.R,
		G:            group.G,
		B:            group.B,
		Source:       domain.HoldSourceUser,
	}

	err = s.withTx(ctx, func(tx pgx.Tx) error {
		if err := repository.CreateHold(ctx, tx, hold); err != nil {
			return err
		}
		return repository.DeleteBeta(ctx, tx, analysisID)
	})
	if err != nil {
		return domain.Hold{}, fmt.Errorf("add hold: %w", err)
	}
	return hold, nil
}

// UpdateHoldGroup moves a hold to another color group and invalidates any
// existing Beta.
func (s *Service) UpdateHoldGroup(ctx context.Context, analysisID, holdID, groupID uuid.UUID) (domain.Hold, error) {
	if err := s.requireCompleted(ctx, analysisID); err != nil {
		return domain.Hold{}, err
	}
	if _, err := repository.GetColorGroup(ctx, s.pool, analysisID, groupID); err != nil {
		return domain.Hold{}, mapNotFound(err)
	}

	var hold domain.Hold
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		var err error
		hold, err = repository.GetHold(ctx, tx, analysisID, holdID)
		if err != nil {
			return err
		}
		if err := repository.UpdateHoldColorGroup(ctx, tx, analysisID, holdID, groupID); err != nil {
			return err
		}
		return repository.DeleteBeta(ctx, tx, analysisID)
	})
	if err != nil {
		return domain.Hold{}, mapNotFound(fmt.Errorf("update hold: %w", err))
	}

	hold.ColorGroupID = &groupID
	return hold, nil
}

// DeleteHold removes a hold and invalidates any existing Beta.
func (s *Service) DeleteHold(ctx context.Context, analysisID, holdID uuid.UUID) error {
	if err := s.requireCompleted(ctx, analysisID); err != nil {
		return err
	}

	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if err := repository.DeleteHold(ctx, tx, analysisID, holdID); err != nil {
			return err
		}
		return repository.DeleteBeta(ctx, tx, analysisID)
	})
	if err != nil {
		return mapNotFound(fmt.Errorf("delete hold: %w", err))
	}
	return nil
}

// BBox is a hold bounding box in normalized image coordinates.
type BBox struct {
	X, Y, W, H float64
}

// Validate enforces the OpenAPI bbox ranges.
func (b BBox) Validate() error {
	if b.X < 0 || b.X > 1 || b.Y < 0 || b.Y > 1 {
		return fmt.Errorf("%w: bbox x/y must be within [0, 1]", ErrInvalid)
	}
	if b.W <= 0 || b.W > 1 || b.H <= 0 || b.H > 1 {
		return fmt.Errorf("%w: bbox w/h must be within (0, 1]", ErrInvalid)
	}
	if b.X+b.W > 1.0000001 || b.Y+b.H > 1.0000001 {
		return fmt.Errorf("%w: bbox must fit inside the image", ErrInvalid)
	}
	return nil
}

func (s *Service) requireCompleted(ctx context.Context, analysisID uuid.UUID) error {
	completed, err := repository.AnalysisCompleted(ctx, s.pool, analysisID)
	if err != nil {
		return mapNotFound(err)
	}
	if !completed {
		return fmt.Errorf("%w: analysis is not completed", ErrConflict)
	}
	return nil
}

func (s *Service) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// sniffImageType returns the canonical media type of image bytes when it is
// one of the accepted formats.
func sniffImageType(data []byte) (string, bool) {
	if isAVIF(data) {
		return "image/avif", true
	}
	detected := http.DetectContentType(data)
	mediaType, _, err := mime.ParseMediaType(detected)
	if err != nil {
		return "", false
	}
	if _, ok := allowedImageTypes[mediaType]; !ok {
		return "", false
	}
	return mediaType, true
}

// isAVIF reports whether data is an AVIF image. Go's content sniffer does not
// recognize AVIF, so the ISO BMFF major brand is checked directly.
func isAVIF(data []byte) bool {
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return false
	}
	brand := string(data[8:12])
	return brand == "avif" || brand == "avis"
}

// mapDetection converts an AI detection result into domain rows, validating
// everything at the service boundary. Bounding boxes are clamped into range;
// degenerate boxes are dropped.
func mapDetection(analysisID uuid.UUID, result ai.DetectionResult) ([]domain.ColorGroup, []domain.Hold, error) {
	groupIDs := make(map[int]uuid.UUID, len(result.ColorGroups))
	groups := make([]domain.ColorGroup, 0, len(result.ColorGroups))
	for _, detected := range result.ColorGroups {
		if detected.Position < 0 {
			return nil, nil, fmt.Errorf("ai returned negative color group position %d", detected.Position)
		}
		if _, dup := groupIDs[detected.Position]; dup {
			return nil, nil, fmt.Errorf("ai returned duplicate color group position %d", detected.Position)
		}
		id := uuid.New()
		groupIDs[detected.Position] = id
		groups = append(groups, domain.ColorGroup{
			ID:         id,
			AnalysisID: analysisID,
			Position:   detected.Position,
			R:          detected.RGB[0],
			G:          detected.RGB[1],
			B:          detected.RGB[2],
			Label:      detected.Label,
		})
	}

	holds := make([]domain.Hold, 0, len(result.Holds))
	for _, detected := range result.Holds {
		groupID, ok := groupIDs[detected.ColorPosition]
		if !ok {
			return nil, nil, fmt.Errorf("ai returned hold with unknown color position %d", detected.ColorPosition)
		}
		bbox, ok := clampBBox(detected.X, detected.Y, detected.W, detected.H)
		if !ok {
			slog.Warn("skipping hold with degenerate bbox", "x", detected.X, "y", detected.Y, "w", detected.W, "h", detected.H)
			continue
		}
		confidence := clampUnit(detected.Confidence)
		holds = append(holds, domain.Hold{
			ID:           uuid.New(),
			AnalysisID:   analysisID,
			ColorGroupID: &groupID,
			X:            bbox.X,
			Y:            bbox.Y,
			W:            bbox.W,
			H:            bbox.H,
			R:            clampByte(detected.RGB[0]),
			G:            clampByte(detected.RGB[1]),
			B:            clampByte(detected.RGB[2]),
			Confidence:   &confidence,
			Source:       domain.HoldSourceAI,
		})
	}
	return groups, holds, nil
}

// mapSequenceSteps converts an AI sequence result into domain steps,
// rejecting out-of-range hold references.
func mapSequenceSteps(holds []domain.Hold, steps []ai.SequenceStep) ([]domain.BetaStep, error) {
	mapped := make([]domain.BetaStep, 0, len(steps))
	seen := make(map[int]bool, len(steps))
	for _, step := range steps {
		if step.HoldIndex < 0 || step.HoldIndex >= len(holds) {
			return nil, fmt.Errorf("ai returned step for unknown hold index %d", step.HoldIndex)
		}
		if seen[step.HoldIndex] {
			return nil, fmt.Errorf("ai returned duplicate step for hold index %d", step.HoldIndex)
		}
		seen[step.HoldIndex] = true
		mapped = append(mapped, domain.BetaStep{
			Position:   step.Position,
			HoldID:     holds[step.HoldIndex].ID,
			Confidence: clampUnit(step.Confidence),
		})
	}
	if len(mapped) == 0 {
		return nil, fmt.Errorf("ai returned an empty sequence")
	}
	return mapped, nil
}

// clampBBox normalizes a detected box into [0, 1] ranges, reporting false
// when the box is degenerate after clamping.
func clampBBox(x, y, w, h float64) (BBox, bool) {
	x = clampUnit(x)
	y = clampUnit(y)
	w = clampUnit(w)
	h = clampUnit(h)
	if x+w > 1 {
		w = 1 - x
	}
	if y+h > 1 {
		h = 1 - y
	}
	if w <= 0 || h <= 0 {
		return BBox{}, false
	}
	return BBox{X: x, Y: y, W: w, H: h}, true
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
