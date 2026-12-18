package usage

import (
	"context"

	"github.com/google/uuid"
)

// TotalsService sums backups for the dashboard. It checks no access.
type TotalsService struct {
	repository *totalsRepository
}

func NewTotalsService(repositories Repositories) *TotalsService {
	return &TotalsService{repository: repositories.totals}
}

// GetDatabaseTotals leaves out the databases without backups.
func (s *TotalsService) GetDatabaseTotals(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]BackupTotals, error) {
	totalsByDatabaseID := make(map[uuid.UUID]BackupTotals, len(databaseIDs))
	if len(databaseIDs) == 0 {
		return totalsByDatabaseID, nil
	}

	counts, err := s.repository.listDatabaseCounts(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	for _, row := range counts {
		totalsByDatabaseID[row.DatabaseID] = BackupTotals{
			BackupsCount:          row.BackupsCount,
			CompletedBackupsCount: row.CompletedBackupsCount,
			FailedBackupsCount:    row.FailedBackupsCount,
			CompletedSizeMb:       row.CompletedSizeMb,
			StoredSizeMb:          0,
		}
	}

	storedSizes, err := s.repository.listDatabaseStoredSizes(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	for databaseID, storedSizeMb := range storedSizes {
		totals := totalsByDatabaseID[databaseID]
		totals.StoredSizeMb = storedSizeMb
		totalsByDatabaseID[databaseID] = totals
	}

	return totalsByDatabaseID, nil
}

func (s *TotalsService) GetInstallationTotals(ctx context.Context) (BackupTotals, error) {
	return s.repository.getInstallationTotals(ctx)
}

// GetStorageSizes leaves out the storages without stored backups.
func (s *TotalsService) GetStorageSizes(
	ctx context.Context,
	storageIDs []uuid.UUID,
) (map[uuid.UUID]float64, error) {
	if len(storageIDs) == 0 {
		return map[uuid.UUID]float64{}, nil
	}

	return s.repository.listStorageStoredSizes(ctx, storageIDs)
}
