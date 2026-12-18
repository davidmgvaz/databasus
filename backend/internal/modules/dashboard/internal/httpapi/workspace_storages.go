package httpapi

import (
	"databasus-backend/internal/modules/dashboard/internal/overview"
	"databasus-backend/internal/modules/storages"
)

func fromWorkspaceStorages(workspaceStorages overview.WorkspaceStorages) DashboardStorages {
	dashboardStorages := make([]DashboardStorage, 0, len(workspaceStorages.Storages))
	for _, storageOverview := range workspaceStorages.Storages {
		dashboardStorages = append(dashboardStorages, fromStorageOverview(storageOverview))
	}

	return DashboardStorages{Storages: dashboardStorages, FreeSpaceBytes: workspaceStorages.FreeSpaceBytes}
}

func fromStorageOverview(storageOverview overview.StorageOverview) DashboardStorage {
	reading := storageOverview.Reading

	var storageSpace *StorageSpace
	if reading.Status == storages.SpaceReadingStatusAvailable {
		storageSpace = &StorageSpace{
			TotalBytes: reading.Space.TotalBytes,
			UsedBytes:  reading.Space.UsedBytes,
			FreeBytes:  reading.Space.FreeBytes,
		}
	}

	var errorMessage *string
	if reading.ErrorMessage != "" {
		errorMessage = &reading.ErrorMessage
	}

	return DashboardStorage{
		Id:                storageOverview.Storage.ID,
		Name:              storageOverview.Storage.Name,
		Type:              StorageType(storageOverview.Storage.Type),
		DatabasesCount:    storageOverview.DatabasesCount,
		StoredSizeMb:      storageOverview.StoredSizeMb,
		SpaceStatus:       StorageSpaceStatus(reading.Status),
		Space:             storageSpace,
		SpaceErrorMessage: errorMessage,
		FullForecast: StorageFullForecast{
			Status:              StorageFullForecastStatus(storageOverview.FullForecast.Status),
			EstimatedFullAt:     toUTC(storageOverview.FullForecast.EstimatedFullAt),
			SampleCount:         storageOverview.FullForecast.SampleCount,
			RequiredSampleCount: storageOverview.FullForecast.RequiredSampleCount,
		},
	}
}
