package space

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type Repositories struct {
	samples *sampleRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{samples: &sampleRepository{db: db}}
}

type sampleRepository struct {
	db *gorm.DB
}

// insertOncePerDay keeps the first sample of a UTC day. The unique constraint decides it, so two racing
// passes cannot count a day twice.
func (r *sampleRepository) insertOncePerDay(ctx context.Context, sample Sample) error {
	err := database.Conn(ctx, r.db).Exec(
		`INSERT INTO storages_space_samples
			(storage_id, sampled_at, sampled_on, total_bytes, used_bytes, free_bytes)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (storage_id, sampled_on) DO NOTHING`,
		sample.StorageID, sample.SampledAt, sample.SampledAt.UTC().Format(time.DateOnly),
		sample.TotalBytes, sample.UsedBytes, sample.FreeBytes,
	).Error
	if err != nil {
		return fmt.Errorf("insert the space sample: %w", err)
	}

	return nil
}

func (r *sampleRepository) listSampledStorageIDs(ctx context.Context, day time.Time) ([]uuid.UUID, error) {
	var storageIDs []uuid.UUID

	err := database.Conn(ctx, r.db).
		Raw("SELECT storage_id FROM storages_space_samples WHERE sampled_on = ?", day.UTC().Format(time.DateOnly)).
		Scan(&storageIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list the storages sampled today: %w", err)
	}

	return storageIDs, nil
}

func (r *sampleRepository) listSince(
	ctx context.Context,
	storageIDs []uuid.UUID,
	since time.Time,
) ([]Sample, error) {
	var samples []Sample

	err := database.Conn(ctx, r.db).Raw(
		`SELECT storage_id, sampled_at, total_bytes, used_bytes, free_bytes
		FROM storages_space_samples
		WHERE storage_id IN ? AND sampled_at >= ?
		ORDER BY storage_id, sampled_at`,
		storageIDs, since,
	).Scan(&samples).Error
	if err != nil {
		return nil, fmt.Errorf("list the space samples: %w", err)
	}

	return samples, nil
}

func (r *sampleRepository) deleteBefore(ctx context.Context, before time.Time) error {
	err := database.Conn(ctx, r.db).Exec("DELETE FROM storages_space_samples WHERE sampled_at < ?", before).Error
	if err != nil {
		return fmt.Errorf("delete expired space samples: %w", err)
	}

	return nil
}
