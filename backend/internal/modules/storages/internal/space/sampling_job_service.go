package space

import (
	"context"
	"slices"
	"time"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages/internal/storage"
)

const (
	// Passes run hourly although a storage is sampled once a day, so a restart or an unreachable remote
	// delays the day's sample instead of losing it.
	samplingInterval = time.Hour
	sampleRetention  = 90 * 24 * time.Hour
)

func (s *Service) GetSamplingJob() background.Job {
	return background.Job{
		Name:       "storage_space_sampling",
		Interval:   samplingInterval,
		Run:        s.recordSamples,
		WakeSignal: nil,
	}
}

func (s *Service) recordSamples(ctx context.Context, now time.Time) error {
	allStorages, err := s.storages.GetAllStorages(ctx)
	if err != nil {
		return err
	}

	sampledStorageIDs, err := s.repository.listSampledStorageIDs(ctx, now)
	if err != nil {
		return err
	}

	dueStorages := slices.DeleteFunc(allStorages, func(listedStorage storage.Storage) bool {
		return slices.Contains(sampledStorageIDs, listedStorage.ID)
	})

	readings, err := s.GetReadings(ctx, dueStorages)
	if err != nil {
		return err
	}

	for _, reading := range readings {
		if reading.Status != ReadingStatusAvailable || reading.Space.TotalBytes <= 0 {
			continue
		}

		err := s.repository.insertOncePerDay(ctx, Sample{
			StorageID:  reading.StorageID,
			SampledAt:  now,
			TotalBytes: reading.Space.TotalBytes,
			UsedBytes:  reading.Space.UsedBytes,
			FreeBytes:  reading.Space.FreeBytes,
		})
		// The storage may be deleted while it is read.
		if err != nil && !database.IsForeignKeyViolation(err) {
			return err
		}
	}

	return s.repository.deleteBefore(ctx, now.Add(-sampleRetention))
}
