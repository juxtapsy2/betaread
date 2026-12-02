package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"betaread/backend/internal/domain"
)

// CreateUpload inserts an upload row and returns it.
func CreateUpload(ctx context.Context, q Querier, contentType string, byteSize int64, storageKey string) (domain.Upload, error) {
	var upload domain.Upload
	err := q.QueryRow(ctx, `
		INSERT INTO uploads (content_type, byte_size, storage_key)
		VALUES ($1, $2, $3)
		RETURNING id, content_type, byte_size, storage_key, created_at`,
		contentType, byteSize, storageKey,
	).Scan(&upload.ID, &upload.ContentType, &upload.ByteSize, &upload.StorageKey, &upload.CreatedAt)
	if err != nil {
		return domain.Upload{}, fmt.Errorf("repository: create upload: %w", err)
	}
	return upload, nil
}

// GetUpload returns the upload with the given id.
func GetUpload(ctx context.Context, q Querier, id uuid.UUID) (domain.Upload, error) {
	var upload domain.Upload
	err := q.QueryRow(ctx, `
		SELECT id, content_type, byte_size, storage_key, created_at
		FROM uploads WHERE id = $1`, id,
	).Scan(&upload.ID, &upload.ContentType, &upload.ByteSize, &upload.StorageKey, &upload.CreatedAt)
	if err != nil {
		return domain.Upload{}, fmt.Errorf("repository: get upload: %w", err)
	}
	return upload, nil
}
