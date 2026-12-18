// Package overview builds the dashboard from the batch reads of the other modules.
package overview

import (
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/healthcheck"
	"databasus-backend/internal/modules/storages"
)

type WorkspaceDashboard struct {
	Databases []DatabaseOverview
	Totals    Totals
}

type DatabaseOverview struct {
	Database databases.Database
	// Storages follow the order of the database's backup config.
	Storages []storages.Storage
	Backups  backups.BackupTotals
	// RecentAttempts are newest first, and empty while the healthcheck is off.
	RecentAttempts []healthcheck.Attempt
}

type Totals struct {
	DatabasesCount int64
	BackupsCount   int64
	StoredSizeMb   float64
}

// GetMeanBackupSizeMb answers false without completed backups.
func (o DatabaseOverview) GetMeanBackupSizeMb() (float64, bool) {
	if o.Backups.CompletedBackupsCount == 0 {
		return 0, false
	}

	return o.Backups.CompletedSizeMb / float64(o.Backups.CompletedBackupsCount), true
}
