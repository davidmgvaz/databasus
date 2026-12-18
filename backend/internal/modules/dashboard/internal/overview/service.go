package overview

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/healthcheck"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

const recentAttemptsLimit = 10

type Deps struct {
	Clock       clock.Source
	Workspaces  workspaces.Module
	Storages    storages.Module
	Databases   databases.Module
	Backups     backups.Module
	Healthcheck healthcheck.Module
}

type Service struct {
	clock       clock.Source
	workspaces  workspaces.Module
	storages    storages.Module
	databases   databases.Module
	backups     backups.Module
	healthcheck healthcheck.Module
}

func NewService(deps Deps) *Service {
	return &Service{
		clock:       deps.Clock,
		workspaces:  deps.Workspaces,
		storages:    deps.Storages,
		databases:   deps.Databases,
		backups:     deps.Backups,
		healthcheck: deps.Healthcheck,
	}
}

func (s *Service) GetWorkspaceDashboard(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
) (WorkspaceDashboard, error) {
	err := s.workspaces.Authorize(ctx, actor, workspaceID, workspaces.ActionView)
	if err != nil {
		return WorkspaceDashboard{}, err
	}

	workspaceDatabases, err := s.databases.ListWorkspaceDatabases(ctx, workspaceID)
	if err != nil {
		return WorkspaceDashboard{}, err
	}

	databaseIDs := getDatabaseIDs(workspaceDatabases)

	backupTotals, err := s.backups.GetDatabaseBackupTotals(ctx, databaseIDs)
	if err != nil {
		return WorkspaceDashboard{}, err
	}

	storagesByDatabaseID, err := s.getConfiguredStorages(ctx, databaseIDs)
	if err != nil {
		return WorkspaceDashboard{}, err
	}

	recentAttempts, err := s.healthcheck.GetRecentAttempts(ctx, databaseIDs, recentAttemptsLimit)
	if err != nil {
		return WorkspaceDashboard{}, err
	}

	dashboard := WorkspaceDashboard{
		Databases: make([]DatabaseOverview, 0, len(workspaceDatabases)),
		Totals:    Totals{DatabasesCount: int64(len(workspaceDatabases)), BackupsCount: 0, StoredSizeMb: 0},
	}

	for _, workspaceDatabase := range workspaceDatabases {
		databaseOverview := DatabaseOverview{
			Database:       workspaceDatabase,
			Storages:       storagesByDatabaseID[workspaceDatabase.ID],
			Backups:        backupTotals[workspaceDatabase.ID],
			RecentAttempts: recentAttempts[workspaceDatabase.ID],
		}

		dashboard.Databases = append(dashboard.Databases, databaseOverview)
		dashboard.Totals.BackupsCount += databaseOverview.Backups.BackupsCount
		dashboard.Totals.StoredSizeMb += databaseOverview.Backups.StoredSizeMb
	}

	return dashboard, nil
}

func (s *Service) GetWorkspaceStorages(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
) (WorkspaceStorages, error) {
	err := s.workspaces.Authorize(ctx, actor, workspaceID, workspaces.ActionView)
	if err != nil {
		return WorkspaceStorages{}, err
	}

	listedStorages, err := s.storages.GetWorkspaceStorages(ctx, workspaceID)
	if err != nil {
		return WorkspaceStorages{}, err
	}

	storageIDs := make([]uuid.UUID, 0, len(listedStorages))
	for _, listedStorage := range listedStorages {
		storageIDs = append(storageIDs, listedStorage.ID)
	}

	databasesCounts, err := s.countDatabasesByStorage(ctx, workspaceID)
	if err != nil {
		return WorkspaceStorages{}, err
	}

	storedSizes, err := s.backups.GetStorageBackupSizes(ctx, storageIDs)
	if err != nil {
		return WorkspaceStorages{}, err
	}

	now := s.clock.Now()

	samples, err := s.storages.GetSpaceSamples(ctx, storageIDs, now.Add(-forecastWindow))
	if err != nil {
		return WorkspaceStorages{}, err
	}

	readings, err := s.storages.GetSpaceReadings(ctx, listedStorages)
	if err != nil {
		return WorkspaceStorages{}, err
	}

	workspaceStorages := WorkspaceStorages{
		Storages:       make([]StorageOverview, 0, len(listedStorages)),
		FreeSpaceBytes: sumFreeSpaceBytes(readings),
	}

	for index, listedStorage := range listedStorages {
		workspaceStorages.Storages = append(workspaceStorages.Storages, StorageOverview{
			Storage:        listedStorage,
			DatabasesCount: databasesCounts[listedStorage.ID],
			StoredSizeMb:   storedSizes[listedStorage.ID],
			Reading:        readings[index],
			FullForecast: forecastFull(forecastInput{
				Reading: readings[index],
				Samples: samples[listedStorage.ID],
				Now:     now,
			}),
		})
	}

	return workspaceStorages, nil
}

// GetInstallationTotals counts every workspace. The contract lets only instance admins call it.
func (s *Service) GetInstallationTotals(ctx context.Context) (Totals, error) {
	allDatabases, err := s.databases.ListAllDatabases(ctx)
	if err != nil {
		return Totals{}, err
	}

	backupTotals, err := s.backups.GetInstallationBackupTotals(ctx)
	if err != nil {
		return Totals{}, err
	}

	return Totals{
		DatabasesCount: int64(len(allDatabases)),
		BackupsCount:   backupTotals.BackupsCount,
		StoredSizeMb:   backupTotals.StoredSizeMb,
	}, nil
}

// GetInstallationFreeSpace answers nil when no storage reports its space. The contract lets only
// instance admins call it.
func (s *Service) GetInstallationFreeSpace(ctx context.Context) (*int64, error) {
	allStorages, err := s.storages.GetAllStorages(ctx)
	if err != nil {
		return nil, err
	}

	readings, err := s.storages.GetSpaceReadings(ctx, allStorages)
	if err != nil {
		return nil, err
	}

	return sumFreeSpaceBytes(readings), nil
}

func (s *Service) getConfiguredStorages(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID][]storages.Storage, error) {
	configuredStorageIDs, err := s.backups.GetConfiguredStorageIDs(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	var usedStorageIDs []uuid.UUID
	for _, storageIDs := range configuredStorageIDs {
		usedStorageIDs = append(usedStorageIDs, storageIDs...)
	}

	usedStorages, err := s.storages.GetStorages(ctx, usedStorageIDs)
	if err != nil {
		return nil, err
	}

	storagesByDatabaseID := make(map[uuid.UUID][]storages.Storage, len(configuredStorageIDs))

	for databaseID, storageIDs := range configuredStorageIDs {
		for _, storageID := range storageIDs {
			index := slices.IndexFunc(usedStorages, func(usedStorage storages.Storage) bool {
				return usedStorage.ID == storageID
			})
			if index >= 0 {
				storagesByDatabaseID[databaseID] = append(storagesByDatabaseID[databaseID], usedStorages[index])
			}
		}
	}

	return storagesByDatabaseID, nil
}

func (s *Service) countDatabasesByStorage(ctx context.Context, workspaceID uuid.UUID) (map[uuid.UUID]int64, error) {
	workspaceDatabases, err := s.databases.ListWorkspaceDatabases(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	configuredStorageIDs, err := s.backups.GetConfiguredStorageIDs(ctx, getDatabaseIDs(workspaceDatabases))
	if err != nil {
		return nil, err
	}

	databasesCounts := map[uuid.UUID]int64{}

	for _, storageIDs := range configuredStorageIDs {
		for _, storageID := range storageIDs {
			databasesCounts[storageID]++
		}
	}

	return databasesCounts, nil
}

func getDatabaseIDs(listedDatabases []databases.Database) []uuid.UUID {
	databaseIDs := make([]uuid.UUID, 0, len(listedDatabases))
	for _, listedDatabase := range listedDatabases {
		databaseIDs = append(databaseIDs, listedDatabase.ID)
	}

	return databaseIDs
}
