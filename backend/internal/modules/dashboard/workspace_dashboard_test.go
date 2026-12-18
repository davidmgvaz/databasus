package dashboard_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestGetWorkspaceDashboard(t *testing.T) {
	t.Parallel()

	t.Run("returns the backup totals of each database when they have backups of every status", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		databaseID := tm.insertDatabaseUsingStorage(t, storageID)

		for _, spec := range []backupSpec{
			{DatabaseID: databaseID, StorageID: storageID, Status: "COMPLETED", SizeMb: 100},
			{DatabaseID: databaseID, StorageID: storageID, Status: "COMPLETED", SizeMb: 50},
			{DatabaseID: databaseID, StorageID: storageID, Status: "FAILED", SizeMb: 900},
			{DatabaseID: databaseID, StorageID: storageID, Status: "CANCELED", SizeMb: 900},
		} {
			tm.insertBackup(t, spec)
		}

		dashboard := getDashboard(t, tm.owner, tm.workspaceID)

		require.Len(t, dashboard.Databases, 1)
		database := dashboard.Databases[0]
		assert.Equal(t, databaseID, database.Id)
		assert.Equal(t, int64(4), database.BackupsCount)
		assert.Equal(t, int64(2), database.CompletedBackupsCount)
		assert.Equal(t, int64(1), database.FailedBackupsCount)
		require.NotNil(t, database.MeanBackupSizeMb)
		assert.InDelta(t, 75.0, *database.MeanBackupSizeMb, 0.001)
		assert.InDelta(t, 150.0, database.TotalStoredSizeMb, 0.001)
		require.Len(t, database.Storages, 1)
		assert.Equal(t, storageID, database.Storages[0].Id)
		assert.Equal(t, int64(1), dashboard.Totals.DatabasesCount)
		assert.Equal(t, int64(4), dashboard.Totals.BackupsCount)
		assert.InDelta(t, 150.0, dashboard.Totals.TotalStoredSizeMb, 0.001)
	})

	t.Run("counts the stored size once per storage when a backup is kept in two", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		firstStorageID, secondStorageID := tm.createLocalStorage(t), tm.createLocalStorage(t)
		databaseID := tm.insertDatabaseUsingStorage(t, firstStorageID)
		tm.app.AppendStorageToBackupConfig(
			t, apptest.StorageUse{DatabaseID: databaseID, StorageID: secondStorageID},
		)
		backupID := tm.insertBackup(
			t, backupSpec{DatabaseID: databaseID, StorageID: firstStorageID, Status: "COMPLETED", SizeMb: 100},
		)
		tm.app.InsertLogicalBackupCopy(t, apptest.LogicalBackupCopyRow{
			BackupID: backupID, StorageID: secondStorageID, Status: apiclient.LogicalBackupCopyStatusSTORED,
		})

		database := getDashboard(t, tm.owner, tm.workspaceID).Databases[0]

		assert.Equal(t, int64(1), database.BackupsCount)
		assert.InDelta(t, 100.0, *database.MeanBackupSizeMb, 0.001)
		assert.InDelta(t, 200.0, database.TotalStoredSizeMb, 0.001)
		require.Len(t, database.Storages, 2)
		assert.Equal(t, firstStorageID, database.Storages[0].Id)
		assert.Equal(t, secondStorageID, database.Storages[1].Id)
	})

	t.Run("adds archived WAL to the stored size when the database is physical", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		databaseID := tm.app.InsertPhysicalDatabase(t, tm.workspaceID)
		tm.app.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
			DatabaseID: databaseID, StorageID: storageID, BackupSizeMb: new(300.0),
			StartLSN: new("0/1000000"), StopLSN: new("0/1800000"),
		})
		tm.app.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
			DatabaseID: databaseID, StorageID: storageID, FileName: new("segment"),
			WalFilename: "000000010000000000000001", StartLSN: "0/1000000", EndLSN: "0/2000000",
			CompressedSizeMb: 16,
		})

		database := getDashboard(t, tm.owner, tm.workspaceID).Databases[0]

		assert.Equal(t, apiclient.DashboardDatabaseTypePOSTGRESPHYSICAL, database.Type)
		assert.Equal(t, int64(1), database.BackupsCount)
		assert.InDelta(t, 300.0, *database.MeanBackupSizeMb, 0.001)
		assert.InDelta(t, 316.0, database.TotalStoredSizeMb, 0.001)
	})

	t.Run("returns the last ten health checks from the newest when there are more", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.app.InsertDatabase(t, tm.workspaceID)
		newestAt := time.Now().UTC().Truncate(time.Second)

		for minutesAgo := range 12 {
			status := "AVAILABLE"
			if minutesAgo == 0 {
				status = "UNAVAILABLE"
			}

			tm.app.ExecuteSQL(t,
				"INSERT INTO healthcheck_attempts (id, database_id, status, created_at) VALUES (?, ?, ?, ?)",
				uuid.New(), databaseID, status, newestAt.Add(-time.Duration(minutesAgo)*time.Minute))
		}

		attempts := getDashboard(t, tm.owner, tm.workspaceID).Databases[0].RecentHealthcheckAttempts

		require.Len(t, attempts, 10)
		assert.Equal(t, newestAt, attempts[0].CreatedAt.UTC())
		assert.Equal(t, apiclient.DatabaseHealthStatusUNAVAILABLE, *attempts[0].Status)
		assert.Equal(t, newestAt.Add(-9*time.Minute), attempts[9].CreatedAt.UTC())
	})

	t.Run("returns no health checks when they are off", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.app.InsertDatabase(t, tm.workspaceID)
		tm.app.ExecuteSQL(t,
			"INSERT INTO healthcheck_attempts (id, database_id, status, created_at) VALUES (?, ?, 'AVAILABLE', now())",
			uuid.New(), databaseID)
		tm.app.ExecuteSQL(t,
			"UPDATE healthcheck_configs SET is_healthcheck_enabled = FALSE WHERE database_id = ?", databaseID)

		database := getDashboard(t, tm.owner, tm.workspaceID).Databases[0]

		assert.Empty(t, database.RecentHealthcheckAttempts)
		assert.Nil(t, database.MeanBackupSizeMb)
	})

	t.Run("leaves out other workspaces when the actor is a viewer", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		tm.app.InsertDatabase(t, apptest.CreateWorkspace(t, tm.owner, "Other").Id)

		dashboard := getDashboard(t, tm.addViewer(t), tm.workspaceID)

		assert.Empty(t, dashboard.Databases)
		assert.Zero(t, dashboard.Totals.DatabasesCount)
	})

	t.Run("returns 404 when the actor is not a member", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		stranger := tm.app.CreateNonAdminUser(t, tm.admin)

		dashboard, err := stranger.Client.GetWorkspaceDashboardWithResponse(t.Context(), tm.workspaceID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, dashboard.StatusCode())

		storages, err := stranger.Client.GetDashboardStoragesWithResponse(t.Context(), tm.workspaceID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, storages.StatusCode())
	})
}

func TestGetInstallationTotals(t *testing.T) {
	t.Parallel()

	t.Run("sums every workspace when the actor is an admin", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		databaseID := tm.insertDatabaseUsingStorage(t, storageID)
		tm.insertBackup(
			t, backupSpec{DatabaseID: databaseID, StorageID: storageID, Status: "COMPLETED", SizeMb: 100},
		)
		tm.app.InsertDatabase(t, apptest.CreateWorkspace(t, tm.owner, "Other").Id)

		response, err := tm.admin.Client.GetInstallationTotalsWithResponse(t.Context())

		require.NoError(t, err)
		require.NotNil(t, response.JSON200, "%s", response.Body)
		assert.Equal(t, int64(2), response.JSON200.DatabasesCount)
		assert.Equal(t, int64(1), response.JSON200.BackupsCount)
		assert.InDelta(t, 100.0, response.JSON200.TotalStoredSizeMb, 0.001)
	})

	t.Run("returns 403 when the actor is not an admin", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)

		totals, err := tm.owner.Client.GetInstallationTotalsWithResponse(t.Context())
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, totals.StatusCode())

		storageTotals, err := tm.owner.Client.GetInstallationStorageTotalsWithResponse(t.Context())
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, storageTotals.StatusCode())
	})
}
