package module

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/usage"
)

func (m *Module) GetDatabaseBackupTotals(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]usage.BackupTotals, error) {
	return m.totals.GetDatabaseTotals(ctx, databaseIDs)
}

func (m *Module) GetInstallationBackupTotals(ctx context.Context) (usage.BackupTotals, error) {
	return m.totals.GetInstallationTotals(ctx)
}

func (m *Module) GetStorageBackupSizes(
	ctx context.Context,
	storageIDs []uuid.UUID,
) (map[uuid.UUID]float64, error) {
	return m.totals.GetStorageSizes(ctx, storageIDs)
}
