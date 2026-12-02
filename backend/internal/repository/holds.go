package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"betaread/backend/internal/domain"
)

// CreateHold inserts a user-added hold.
func CreateHold(ctx context.Context, q Querier, hold domain.Hold) error {
	_, err := q.Exec(ctx, `
		INSERT INTO holds (id, analysis_id, color_group_id, x, y, w, h, r, g, b, confidence, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		hold.ID, hold.AnalysisID, hold.ColorGroupID, hold.X, hold.Y, hold.W, hold.H,
		hold.R, hold.G, hold.B, hold.Confidence, hold.Source)
	if err != nil {
		return fmt.Errorf("repository: create hold: %w", err)
	}
	return nil
}

// GetHold returns one hold scoped to its analysis.
func GetHold(ctx context.Context, q Querier, analysisID, holdID uuid.UUID) (domain.Hold, error) {
	var hold domain.Hold
	err := q.QueryRow(ctx, `
		SELECT id, analysis_id, color_group_id, x, y, w, h, r, g, b, confidence, source, created_at
		FROM holds
		WHERE analysis_id = $1 AND id = $2`, analysisID, holdID,
	).Scan(&hold.ID, &hold.AnalysisID, &hold.ColorGroupID, &hold.X, &hold.Y, &hold.W, &hold.H,
		&hold.R, &hold.G, &hold.B, &hold.Confidence, &hold.Source, &hold.CreatedAt)
	if err != nil {
		return domain.Hold{}, fmt.Errorf("repository: get hold: %w", err)
	}
	return hold, nil
}

// UpdateHoldColorGroup moves a hold to another color group.
func UpdateHoldColorGroup(ctx context.Context, q Querier, analysisID, holdID, groupID uuid.UUID) error {
	tag, err := q.Exec(ctx, `
		UPDATE holds SET color_group_id = $3
		WHERE analysis_id = $1 AND id = $2`, analysisID, holdID, groupID)
	if err != nil {
		return fmt.Errorf("repository: update hold color group: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("hold %s: %w", holdID, ErrNotFound)
	}
	return nil
}

// DeleteHold removes a hold. Beta steps referencing it cascade via the
// beta_steps foreign key; callers should also invalidate the Beta itself.
func DeleteHold(ctx context.Context, q Querier, analysisID, holdID uuid.UUID) error {
	tag, err := q.Exec(ctx, `
		DELETE FROM holds
		WHERE analysis_id = $1 AND id = $2`, analysisID, holdID)
	if err != nil {
		return fmt.Errorf("repository: delete hold: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("hold %s: %w", holdID, ErrNotFound)
	}
	return nil
}
