package httpapi

import (
	"time"

	"databasus-backend/internal/modules/dashboard/internal/overview"
)

func fromWorkspaceDashboard(dashboard overview.WorkspaceDashboard) WorkspaceDashboard {
	dashboardDatabases := make([]DashboardDatabase, 0, len(dashboard.Databases))
	for _, databaseOverview := range dashboard.Databases {
		dashboardDatabases = append(dashboardDatabases, fromDatabaseOverview(databaseOverview))
	}

	return WorkspaceDashboard{Databases: dashboardDatabases, Totals: fromTotals(dashboard.Totals)}
}

func fromTotals(totals overview.Totals) DashboardTotals {
	return DashboardTotals{
		DatabasesCount:    totals.DatabasesCount,
		BackupsCount:      totals.BackupsCount,
		TotalStoredSizeMb: totals.StoredSizeMb,
	}
}

func fromDatabaseOverview(databaseOverview overview.DatabaseOverview) DashboardDatabase {
	database := databaseOverview.Database

	databaseStorages := make([]DashboardDatabaseStorage, 0, len(databaseOverview.Storages))
	for _, storage := range databaseOverview.Storages {
		databaseStorages = append(databaseStorages, DashboardDatabaseStorage{
			Id:   storage.ID,
			Name: storage.Name,
			Type: StorageType(storage.Type),
		})
	}

	attempts := make([]DashboardHealthcheckAttempt, 0, len(databaseOverview.RecentAttempts))
	for _, attempt := range databaseOverview.RecentAttempts {
		attempts = append(attempts, DashboardHealthcheckAttempt{
			Status:    new(DatabaseHealthStatus(attempt.Status)),
			CreatedAt: attempt.CreatedAt.UTC(),
		})
	}

	var healthStatus *DatabaseHealthStatus
	if database.HealthStatus != nil {
		healthStatus = new(DatabaseHealthStatus(*database.HealthStatus))
	}

	var meanBackupSizeMb *float64
	if meanSizeMb, isKnown := databaseOverview.GetMeanBackupSizeMb(); isKnown {
		meanBackupSizeMb = &meanSizeMb
	}

	return DashboardDatabase{
		Id:                        database.ID,
		Name:                      database.Name,
		Type:                      DashboardDatabaseType(database.Type),
		HealthStatus:              healthStatus,
		LastBackupTime:            toUTC(database.LastBackupTime),
		LastBackupErrorMessage:    database.LastBackupErrorMessage,
		Storages:                  databaseStorages,
		BackupsCount:              databaseOverview.Backups.BackupsCount,
		CompletedBackupsCount:     databaseOverview.Backups.CompletedBackupsCount,
		FailedBackupsCount:        databaseOverview.Backups.FailedBackupsCount,
		MeanBackupSizeMb:          meanBackupSizeMb,
		TotalStoredSizeMb:         databaseOverview.Backups.StoredSizeMb,
		RecentHealthcheckAttempts: attempts,
	}
}

func toUTC(moment *time.Time) *time.Time {
	if moment == nil {
		return nil
	}

	return new(moment.UTC())
}
