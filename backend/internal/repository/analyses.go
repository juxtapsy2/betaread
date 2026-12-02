package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"betaread/backend/internal/domain"
)

// CreateAnalysis inserts a pending analysis job for an upload.
func CreateAnalysis(ctx context.Context, q Querier, uploadID uuid.UUID) (domain.Analysis, error) {
	var analysis domain.Analysis
	err := q.QueryRow(ctx, `
		INSERT INTO analyses (upload_id, status)
		VALUES ($1, 'pending')
		RETURNING id, upload_id, status, error, width, height, created_at, completed_at`,
		uploadID,
	).Scan(&analysis.ID, &analysis.UploadID, &analysis.Status, &analysis.Error,
		&analysis.Width, &analysis.Height, &analysis.CreatedAt, &analysis.CompletedAt)
	if err != nil {
		return domain.Analysis{}, fmt.Errorf("repository: create analysis: %w", err)
	}
	return analysis, nil
}

// GetAnalysis returns one analysis row.
func GetAnalysis(ctx context.Context, q Querier, id uuid.UUID) (domain.Analysis, error) {
	var analysis domain.Analysis
	err := q.QueryRow(ctx, `
		SELECT id, upload_id, status, error, width, height, created_at, completed_at
		FROM analyses WHERE id = $1`, id,
	).Scan(&analysis.ID, &analysis.UploadID, &analysis.Status, &analysis.Error,
		&analysis.Width, &analysis.Height, &analysis.CreatedAt, &analysis.CompletedAt)
	if err != nil {
		return domain.Analysis{}, fmt.Errorf("repository: get analysis: %w", err)
	}
	return analysis, nil
}

// ListAnalyses returns the most recent analyses, newest first.
func ListAnalyses(ctx context.Context, q Querier, limit int) ([]domain.Analysis, error) {
	rows, err := q.Query(ctx, `
		SELECT id, upload_id, status, error, width, height, created_at, completed_at
		FROM analyses
		ORDER BY created_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("repository: list analyses: %w", err)
	}
	defer rows.Close()

	analyses := make([]domain.Analysis, 0)
	for rows.Next() {
		var analysis domain.Analysis
		if err := rows.Scan(&analysis.ID, &analysis.UploadID, &analysis.Status, &analysis.Error,
			&analysis.Width, &analysis.Height, &analysis.CreatedAt, &analysis.CompletedAt); err != nil {
			return nil, fmt.Errorf("repository: scan analysis: %w", err)
		}
		analyses = append(analyses, analysis)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate analyses: %w", err)
	}
	return analyses, nil
}

// MarkProcessing moves a pending analysis to processing. It reports false
// when the row was not in pending state (already claimed or gone).
func MarkProcessing(ctx context.Context, q Querier, id uuid.UUID) (bool, error) {
	tag, err := q.Exec(ctx, `
		UPDATE analyses SET status = 'processing'
		WHERE id = $1 AND status = 'pending'`, id)
	if err != nil {
		return false, fmt.Errorf("repository: mark processing: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// CompleteAnalysis atomically stores detection results and marks the
// analysis completed. colorGroups must carry their IDs and positions;
// holds must reference those group IDs.
func CompleteAnalysis(ctx context.Context, q *pgxpool.Pool, id uuid.UUID, width, height int, groups []domain.ColorGroup, holds []domain.Hold) error {
	tx, err := q.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin complete analysis: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE analyses
		SET status = 'completed', error = NULL, width = $2, height = $3, completed_at = now()
		WHERE id = $1`, id, width, height)
	if err != nil {
		return fmt.Errorf("repository: complete analysis: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("analysis %s: %w", id, ErrNotFound)
	}

	for _, group := range groups {
		if _, err := tx.Exec(ctx, `
			INSERT INTO color_groups (id, analysis_id, position, r, g, b, label)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			group.ID, id, group.Position, group.R, group.G, group.B, group.Label); err != nil {
			return fmt.Errorf("repository: insert color group: %w", err)
		}
	}

	for _, hold := range holds {
		if _, err := tx.Exec(ctx, `
			INSERT INTO holds (id, analysis_id, color_group_id, x, y, w, h, r, g, b, confidence, source)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			hold.ID, id, hold.ColorGroupID, hold.X, hold.Y, hold.W, hold.H,
			hold.R, hold.G, hold.B, hold.Confidence, hold.Source); err != nil {
			return fmt.Errorf("repository: insert hold: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("repository: commit complete analysis: %w", err)
	}
	return nil
}

// FailAnalysis marks an analysis failed with a sanitized message.
func FailAnalysis(ctx context.Context, q Querier, id uuid.UUID, message string) error {
	_, err := q.Exec(ctx, `
		UPDATE analyses
		SET status = 'failed', error = $2, completed_at = now()
		WHERE id = $1`, id, message)
	if err != nil {
		return fmt.Errorf("repository: fail analysis: %w", err)
	}
	return nil
}

// GetColorGroups returns all color groups of an analysis ordered by position.
func GetColorGroups(ctx context.Context, q Querier, analysisID uuid.UUID) ([]domain.ColorGroup, error) {
	rows, err := q.Query(ctx, `
		SELECT id, analysis_id, position, r, g, b, label
		FROM color_groups
		WHERE analysis_id = $1
		ORDER BY position`, analysisID)
	if err != nil {
		return nil, fmt.Errorf("repository: list color groups: %w", err)
	}
	defer rows.Close()

	groups := make([]domain.ColorGroup, 0)
	for rows.Next() {
		var group domain.ColorGroup
		if err := rows.Scan(&group.ID, &group.AnalysisID, &group.Position, &group.R, &group.G, &group.B, &group.Label); err != nil {
			return nil, fmt.Errorf("repository: scan color group: %w", err)
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate color groups: %w", err)
	}
	return groups, nil
}

// GetColorGroup returns one color group scoped to its analysis.
func GetColorGroup(ctx context.Context, q Querier, analysisID, groupID uuid.UUID) (domain.ColorGroup, error) {
	var group domain.ColorGroup
	err := q.QueryRow(ctx, `
		SELECT id, analysis_id, position, r, g, b, label
		FROM color_groups
		WHERE analysis_id = $1 AND id = $2`, analysisID, groupID,
	).Scan(&group.ID, &group.AnalysisID, &group.Position, &group.R, &group.G, &group.B, &group.Label)
	if err != nil {
		return domain.ColorGroup{}, fmt.Errorf("repository: get color group: %w", err)
	}
	return group, nil
}

// GetHolds returns all holds of an analysis ordered by vertical position.
func GetHolds(ctx context.Context, q Querier, analysisID uuid.UUID) ([]domain.Hold, error) {
	rows, err := q.Query(ctx, `
		SELECT id, analysis_id, color_group_id, x, y, w, h, r, g, b, confidence, source, created_at
		FROM holds
		WHERE analysis_id = $1
		ORDER BY y DESC, x`, analysisID)
	if err != nil {
		return nil, fmt.Errorf("repository: list holds: %w", err)
	}
	defer rows.Close()

	holds := make([]domain.Hold, 0)
	for rows.Next() {
		var hold domain.Hold
		if err := rows.Scan(&hold.ID, &hold.AnalysisID, &hold.ColorGroupID, &hold.X, &hold.Y, &hold.W, &hold.H,
			&hold.R, &hold.G, &hold.B, &hold.Confidence, &hold.Source, &hold.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan hold: %w", err)
		}
		holds = append(holds, hold)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate holds: %w", err)
	}
	return holds, nil
}

// GetHoldsInGroup returns the holds of one color group ordered vertically.
func GetHoldsInGroup(ctx context.Context, q Querier, analysisID, groupID uuid.UUID) ([]domain.Hold, error) {
	rows, err := q.Query(ctx, `
		SELECT id, analysis_id, color_group_id, x, y, w, h, r, g, b, confidence, source, created_at
		FROM holds
		WHERE analysis_id = $1 AND color_group_id = $2
		ORDER BY y DESC, x`, analysisID, groupID)
	if err != nil {
		return nil, fmt.Errorf("repository: list holds in group: %w", err)
	}
	defer rows.Close()

	holds := make([]domain.Hold, 0)
	for rows.Next() {
		var hold domain.Hold
		if err := rows.Scan(&hold.ID, &hold.AnalysisID, &hold.ColorGroupID, &hold.X, &hold.Y, &hold.W, &hold.H,
			&hold.R, &hold.G, &hold.B, &hold.Confidence, &hold.Source, &hold.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan hold: %w", err)
		}
		holds = append(holds, hold)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate holds: %w", err)
	}
	return holds, nil
}

// AnalysisCompleted reports whether the analysis exists and is completed.
func AnalysisCompleted(ctx context.Context, q Querier, id uuid.UUID) (bool, error) {
	var status domain.AnalysisStatus
	err := q.QueryRow(ctx, `SELECT status FROM analyses WHERE id = $1`, id).Scan(&status)
	if err != nil {
		return false, fmt.Errorf("repository: get analysis status: %w", err)
	}
	return status == domain.AnalysisStatusCompleted, nil
}
