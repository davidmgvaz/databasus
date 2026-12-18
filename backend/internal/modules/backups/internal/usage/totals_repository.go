package usage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type totalsRepository struct {
	db *gorm.DB
}

const catalogBackups = `(
	SELECT database_id, status, backup_size_mb FROM backups_logical
	UNION ALL
	SELECT database_id, status, backup_size_mb FROM backups_physical
) AS catalog_backups`

const countColumns = `COUNT(*) AS backups_count,
	COUNT(*) FILTER (WHERE status = 'COMPLETED') AS completed_backups_count,
	COUNT(*) FILTER (WHERE status IN ('FAILED', 'ERROR', 'CHAIN_BROKEN')) AS failed_backups_count,
	COALESCE(SUM(backup_size_mb) FILTER (WHERE status = 'COMPLETED'), 0) AS completed_size_mb`

// storedCopies follows the rules of usageRepository.getTotal, for many databases or storages at once.
const storedCopies = `(
	SELECT backups_logical.database_id, backups_logical_copies.storage_id, backups_logical.backup_size_mb AS size_mb
	FROM backups_logical_copies
	JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
	WHERE backups_logical.status = 'COMPLETED' AND backups_logical_copies.status = 'STORED'
	UNION ALL
	SELECT backups_physical.database_id, backups_physical_copies.storage_id, backups_physical.backup_size_mb
	FROM backups_physical_copies
	JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
	WHERE backups_physical.status = 'COMPLETED' AND backups_physical_copies.status = 'STORED'
	UNION ALL
	SELECT backups_physical_wal_segments.database_id, backups_physical_wal_segment_copies.storage_id,
		backups_physical_wal_segments.compressed_size_mb
	FROM backups_physical_wal_segment_copies
	JOIN backups_physical_wal_segments
		ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
	WHERE backups_physical_wal_segments.committed_at IS NOT NULL
		AND backups_physical_wal_segment_copies.status = 'STORED'
) AS stored_copies`

func (r *totalsRepository) listDatabaseCounts(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) ([]databaseCountsRow, error) {
	var rows []databaseCountsRow

	err := database.Conn(ctx, r.db).Raw(
		"SELECT database_id, "+countColumns+" FROM "+catalogBackups+" WHERE database_id IN ? GROUP BY database_id",
		databaseIDs,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("count the backups of the databases: %w", err)
	}

	return rows, nil
}

func (r *totalsRepository) listDatabaseStoredSizes(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]float64, error) {
	return r.listStoredSizes(ctx, "database_id", databaseIDs)
}

func (r *totalsRepository) listStorageStoredSizes(
	ctx context.Context,
	storageIDs []uuid.UUID,
) (map[uuid.UUID]float64, error) {
	return r.listStoredSizes(ctx, "storage_id", storageIDs)
}

func (r *totalsRepository) listStoredSizes(
	ctx context.Context,
	ownerColumn string,
	ownerIDs []uuid.UUID,
) (map[uuid.UUID]float64, error) {
	var rows []storedSizeRow

	err := database.Conn(ctx, r.db).Raw(
		"SELECT "+ownerColumn+" AS owner_id, SUM(size_mb) AS size_mb FROM "+storedCopies+
			" WHERE "+ownerColumn+" IN ? GROUP BY "+ownerColumn,
		ownerIDs,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("sum the stored copies: %w", err)
	}

	sizesByOwnerID := make(map[uuid.UUID]float64, len(rows))
	for _, row := range rows {
		sizesByOwnerID[row.OwnerID] = row.SizeMb
	}

	return sizesByOwnerID, nil
}

func (r *totalsRepository) getInstallationTotals(ctx context.Context) (BackupTotals, error) {
	var totals BackupTotals

	err := database.Conn(ctx, r.db).Raw(
		"SELECT " + countColumns + ", (SELECT COALESCE(SUM(size_mb), 0) FROM " + storedCopies +
			") AS stored_size_mb FROM " + catalogBackups,
	).Scan(&totals).Error
	if err != nil {
		return BackupTotals{}, fmt.Errorf("sum the backups of the installation: %w", err)
	}

	return totals, nil
}
