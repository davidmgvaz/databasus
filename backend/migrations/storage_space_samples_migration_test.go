package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorageSpaceSamplesMigration(t *testing.T) {
	t.Parallel()

	t.Run("keeps the recorded samples when an installation with them is upgraded", func(t *testing.T) {
		t.Parallel()
		// The installation stopped at the dashboard's last release, before storages became a module.
		const migrationName = "20261018195439_add_physical_wal_stream_samples.sql"
		db := openDatabaseMigratedBefore(t, migrationName)
		storageID := uuid.New()
		execute(t, db, "INSERT INTO storages (id, type, name, workspace_id) VALUES (?, 'LOCAL', 'local', ?)",
			storageID, insertWorkspace(t, db))
		execute(t, db, "INSERT INTO local_storages (storage_id) VALUES (?)", storageID)
		execute(t, db, `INSERT INTO storage_usage_samples
			(storage_id, sampled_at, sampled_on, total_bytes, used_bytes, free_bytes)
			VALUES (?, '2026-10-12 09:00+00', '2026-10-12', 100, 40, 60),
				(?, '2026-10-13 09:00+00', '2026-10-13', 100, 41, 59)`, storageID, storageID)

		applyAllMigrations(t, db, migrationName)

		var usedBytes []int64
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT used_bytes FROM storages_space_samples WHERE storage_id = ? ORDER BY sampled_on", storageID,
		).Scan(&usedBytes).Error)
		assert.Equal(t, []int64{40, 41}, usedBytes)
	})
}
