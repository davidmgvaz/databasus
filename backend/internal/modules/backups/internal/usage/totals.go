package usage

import "github.com/google/uuid"

// BackupTotals sum the backups the catalog holds, logical and physical alike.
type BackupTotals struct {
	// BackupsCount counts full and incremental backups of every status, and no WAL segments.
	BackupsCount          int64
	CompletedBackupsCount int64
	FailedBackupsCount    int64
	// CompletedSizeMb counts each completed backup once, however many storages keep it.
	CompletedSizeMb float64
	// StoredSizeMb is the space backups and WAL segments take: each counts once per stored copy.
	StoredSizeMb float64
}

type databaseCountsRow struct {
	DatabaseID            uuid.UUID
	BackupsCount          int64
	CompletedBackupsCount int64
	FailedBackupsCount    int64
	CompletedSizeMb       float64
}

type storedSizeRow struct {
	OwnerID uuid.UUID
	SizeMb  float64
}
