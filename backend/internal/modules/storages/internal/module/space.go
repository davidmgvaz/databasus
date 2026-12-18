package module

import (
	"context"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages/internal/space"
	"databasus-backend/internal/modules/storages/internal/storage"
)

func (m *Module) GetWorkspaceStorages(ctx context.Context, workspaceID uuid.UUID) ([]storage.Storage, error) {
	return m.storages.GetWorkspaceStorages(ctx, workspaceID)
}

func (m *Module) GetSpaceReadings(ctx context.Context, storagesToRead []storage.Storage) ([]space.Reading, error) {
	return m.spaces.GetReadings(ctx, storagesToRead)
}

func (m *Module) GetSpaceSamples(
	ctx context.Context,
	storageIDs []uuid.UUID,
	since time.Time,
) (map[uuid.UUID][]space.Sample, error) {
	return m.spaces.GetSamplesSince(ctx, storageIDs, since)
}
