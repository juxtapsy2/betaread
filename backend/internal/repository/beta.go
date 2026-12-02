package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"betaread/backend/internal/domain"
)

// GetBeta returns the current Beta of an analysis with its steps. It
// returns pgx.ErrNoRows when no Beta has been generated.
func GetBeta(ctx context.Context, q Querier, analysisID uuid.UUID) (domain.Beta, error) {
	var beta domain.Beta
	var notesJSON []byte
	err := q.QueryRow(ctx, `
		SELECT id, analysis_id, overall_confidence, notes, confirmed, created_at
		FROM betas WHERE analysis_id = $1`, analysisID,
	).Scan(&beta.ID, &beta.AnalysisID, &beta.OverallConfidence, &notesJSON, &beta.Confirmed, &beta.CreatedAt)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("repository: get beta: %w", err)
	}

	if err := json.Unmarshal(notesJSON, &beta.Notes); err != nil {
		return domain.Beta{}, fmt.Errorf("repository: decode beta notes: %w", err)
	}

	rows, err := q.Query(ctx, `
		SELECT position, hold_id, confidence
		FROM beta_steps
		WHERE beta_id = $1
		ORDER BY position`, beta.ID)
	if err != nil {
		return domain.Beta{}, fmt.Errorf("repository: list beta steps: %w", err)
	}
	defer rows.Close()

	beta.Steps = make([]domain.BetaStep, 0)
	for rows.Next() {
		var step domain.BetaStep
		if err := rows.Scan(&step.Position, &step.HoldID, &step.Confidence); err != nil {
			return domain.Beta{}, fmt.Errorf("repository: scan beta step: %w", err)
		}
		beta.Steps = append(beta.Steps, step)
	}
	if err := rows.Err(); err != nil {
		return domain.Beta{}, fmt.Errorf("repository: iterate beta steps: %w", err)
	}

	return beta, nil
}

// ReplaceBeta atomically replaces the analysis's Beta with a new one.
func ReplaceBeta(ctx context.Context, q *pgxpool.Pool, beta domain.Beta) error {
	tx, err := q.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin replace beta: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM betas WHERE analysis_id = $1`, beta.AnalysisID); err != nil {
		return fmt.Errorf("repository: delete previous beta: %w", err)
	}

	notesJSON, err := json.Marshal(beta.Notes)
	if err != nil {
		return fmt.Errorf("repository: encode beta notes: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO betas (id, analysis_id, overall_confidence, notes, confirmed)
		VALUES ($1, $2, $3, $4, $5)`,
		beta.ID, beta.AnalysisID, beta.OverallConfidence, notesJSON, beta.Confirmed)
	if err != nil {
		return fmt.Errorf("repository: insert beta: %w", err)
	}

	for _, step := range beta.Steps {
		if _, err := tx.Exec(ctx, `
			INSERT INTO beta_steps (beta_id, position, hold_id, confidence)
			VALUES ($1, $2, $3, $4)`,
			beta.ID, step.Position, step.HoldID, step.Confidence); err != nil {
			return fmt.Errorf("repository: insert beta step: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("repository: commit replace beta: %w", err)
	}
	return nil
}

// SetBetaConfirmed toggles the confirmation flag of the current Beta. It
// reports false when the analysis has no Beta.
func SetBetaConfirmed(ctx context.Context, q Querier, analysisID uuid.UUID, confirmed bool) (bool, error) {
	tag, err := q.Exec(ctx, `
		UPDATE betas SET confirmed = $2
		WHERE analysis_id = $1`, analysisID, confirmed)
	if err != nil {
		return false, fmt.Errorf("repository: set beta confirmed: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// DeleteBeta removes the current Beta of an analysis, if any.
func DeleteBeta(ctx context.Context, q Querier, analysisID uuid.UUID) error {
	if _, err := q.Exec(ctx, `DELETE FROM betas WHERE analysis_id = $1`, analysisID); err != nil {
		return fmt.Errorf("repository: delete beta: %w", err)
	}
	return nil
}
