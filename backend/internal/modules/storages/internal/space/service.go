package space

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/cache"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/storage"
)

const (
	// A remote that hangs must not hold the dashboard open, and a healthy one answers well inside this.
	probeTimeout = 15 * time.Second

	// Any workspace member can refresh the dashboard, so readings are reused for a minute and the
	// number of remote connections open at once is capped across all requests.
	readingLifetime   = time.Minute
	maxParallelProbes = 4
)

type Deps struct {
	Repositories Repositories
	Storages     *storage.Service
	Settings     *storage.SettingsReader
	Registry     *providers.Registry
	Cache        cache.Store
	Logger       *slog.Logger
}

type Service struct {
	repository *sampleRepository
	storages   *storage.Service
	settings   *storage.SettingsReader
	registry   *providers.Registry
	readings   *cache.JSONStore[Reading]
	probeSlots chan struct{}
	logger     *slog.Logger
}

func NewService(deps Deps) *Service {
	return &Service{
		repository: deps.Repositories.samples,
		storages:   deps.Storages,
		settings:   deps.Settings,
		registry:   deps.Registry,
		readings:   cache.NewJSONStoreWithLifetime[Reading](deps.Cache, "storages_space:", readingLifetime),
		probeSlots: make(chan struct{}, maxParallelProbes),
		logger:     deps.Logger,
	}
}

// GetReadings answers one reading per storage in the order of storagesToRead. A storage that cannot be
// read gets a reading with an error, so it never hides the others.
func (s *Service) GetReadings(ctx context.Context, storagesToRead []storage.Storage) ([]Reading, error) {
	readings := make([]Reading, len(storagesToRead))
	probes := background.New(background.Deps{Logger: s.logger})

	for index, storageToRead := range storagesToRead {
		// A probe that panics leaves this answer in place.
		readings[index] = newErrorReading(storageToRead.ID, "the space could not be read")

		probes.Go(ctx, "storage_space_probe", func(ctx context.Context) error {
			readings[index] = s.getCachedOrProbed(ctx, storageToRead)

			return nil
		})
	}

	// The probes write into readings until they return, and each ends soon after ctx does.
	if err := probes.Wait(context.WithoutCancel(ctx)); err != nil {
		return nil, err
	}

	return readings, nil
}

// GetSamplesSince groups the samples by storage, each group from the oldest to the newest.
func (s *Service) GetSamplesSince(
	ctx context.Context,
	storageIDs []uuid.UUID,
	since time.Time,
) (map[uuid.UUID][]Sample, error) {
	samplesByStorageID := make(map[uuid.UUID][]Sample, len(storageIDs))
	if len(storageIDs) == 0 {
		return samplesByStorageID, nil
	}

	samples, err := s.repository.listSince(ctx, storageIDs, since)
	if err != nil {
		return nil, err
	}

	for _, sample := range samples {
		samplesByStorageID[sample.StorageID] = append(samplesByStorageID[sample.StorageID], sample)
	}

	return samplesByStorageID, nil
}

func (s *Service) getCachedOrProbed(ctx context.Context, storageToRead storage.Storage) Reading {
	cacheKey := storageToRead.ID.String()

	cachedReading, err := s.readings.Get(ctx, cacheKey)
	if err != nil {
		s.logger.WarnContext(ctx, "cached storage space is unreadable",
			slog.String("storage_id", storageToRead.ID.String()), slog.Any("error", err))
	}

	if cachedReading != nil {
		return *cachedReading
	}

	select {
	case s.probeSlots <- struct{}{}:
		defer func() { <-s.probeSlots }()
	case <-ctx.Done():
		return newErrorReading(storageToRead.ID, ctx.Err().Error())
	}

	reading := s.probe(ctx, storageToRead)

	// A request the user left says nothing about the storage, so its failure is not kept.
	if ctx.Err() != nil {
		return reading
	}

	if err := s.readings.Set(ctx, cacheKey, reading); err != nil {
		s.logger.WarnContext(ctx, "storage space is not cached",
			slog.String("storage_id", storageToRead.ID.String()), slog.Any("error", err))
	}

	return reading
}

func (s *Service) probe(ctx context.Context, storageToRead storage.Storage) Reading {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	storageSpace, err := s.readSpace(ctx, storageToRead)
	if errors.Is(err, providers.ErrSpaceNotReported) {
		return Reading{
			StorageID:    storageToRead.ID,
			Status:       ReadingStatusUnavailable,
			Space:        providers.Space{},
			ErrorMessage: "",
		}
	}

	if err != nil {
		return newErrorReading(storageToRead.ID, err.Error())
	}

	return Reading{
		StorageID:    storageToRead.ID,
		Status:       ReadingStatusAvailable,
		Space:        storageSpace,
		ErrorMessage: "",
	}
}

func (s *Service) readSpace(ctx context.Context, storageToRead storage.Storage) (providers.Space, error) {
	provider, err := s.registry.GetProvider(storageToRead.Type)
	if err != nil {
		return providers.Space{}, err
	}

	spaceReporter, isReporting := provider.(providers.SpaceReporter)
	if !isReporting {
		return providers.Space{}, providers.ErrSpaceNotReported
	}

	settings, err := s.settings.GetSettings(ctx, storageToRead.ID)
	if err != nil {
		return providers.Space{}, fmt.Errorf("read the storage settings: %w", err)
	}

	return spaceReporter.GetSpace(ctx, providers.Location{StorageID: storageToRead.ID, Settings: settings})
}

func newErrorReading(storageID uuid.UUID, message string) Reading {
	return Reading{StorageID: storageID, Status: ReadingStatusError, Space: providers.Space{}, ErrorMessage: message}
}
