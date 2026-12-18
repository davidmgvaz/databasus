package dashboard_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const samplingJobName = "storage_space_sampling"

func TestGetDashboardStorages(t *testing.T) {
	t.Parallel()

	t.Run("returns the space and the stored size when the storage is local", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		databaseID := tm.insertDatabaseUsingStorage(t, storageID)
		tm.insertBackup(
			t, backupSpec{DatabaseID: databaseID, StorageID: storageID, Status: "COMPLETED", SizeMb: 100},
		)

		storages := getDashboardStorages(t, tm.addViewer(t), tm.workspaceID).Storages

		require.Len(t, storages, 1)
		assert.Equal(t, int64(1), storages[0].DatabasesCount)
		assert.InDelta(t, 100.0, storages[0].StoredSizeMb, 0.001)
		assert.Equal(t, apiclient.StorageSpaceStatusAVAILABLE, storages[0].SpaceStatus)
		require.NotNil(t, storages[0].Space)
		assert.Positive(t, storages[0].Space.TotalBytes)
		assert.Equal(t, apiclient.StorageFullForecastStatusCOLLECTING, storages[0].FullForecast.Status)
	})

	t.Run("counts the free space once when two local storages share a disk", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		tm.createLocalStorage(t)
		tm.createLocalStorage(t)

		dashboardStorages := getDashboardStorages(t, tm.owner, tm.workspaceID)

		require.Len(t, dashboardStorages.Storages, 2)
		require.NotNil(t, dashboardStorages.FreeSpaceBytes)

		// The two readings are taken a moment apart, so either one may be the counted one.
		assert.Contains(t, []int64{
			dashboardStorages.Storages[0].Space.FreeBytes, dashboardStorages.Storages[1].Space.FreeBytes,
		}, *dashboardStorages.FreeSpaceBytes)

		installation, err := tm.admin.Client.GetInstallationStorageTotalsWithResponse(t.Context())
		require.NoError(t, err)
		require.NotNil(t, installation.JSON200, "%s", installation.Body)
		assert.Equal(t, *dashboardStorages.FreeSpaceBytes, *installation.JSON200.FreeSpaceBytes)
	})

	t.Run("keeps the other storages when one does not report or cannot be read", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		tm.createLocalStorage(t)
		ftpStorageID := createFtpStorage(t, tm)
		sftpStorageID := createUnreachableSftpStorage(t, tm)

		dashboardStorages := getDashboardStorages(t, tm.owner, tm.workspaceID)

		require.Len(t, dashboardStorages.Storages, 3)
		assert.NotNil(t, dashboardStorages.FreeSpaceBytes)

		for _, storage := range dashboardStorages.Storages {
			switch storage.Id {
			case ftpStorageID:
				assert.Equal(t, apiclient.StorageSpaceStatusUNAVAILABLE, storage.SpaceStatus)
				assert.Equal(t, apiclient.StorageFullForecastStatusNOTAPPLICABLE, storage.FullForecast.Status)
			case sftpStorageID:
				assert.Equal(t, apiclient.StorageSpaceStatusERROR, storage.SpaceStatus)
				require.NotNil(t, storage.SpaceErrorMessage)
				assert.Nil(t, storage.Space)
			default:
				assert.Equal(t, apiclient.StorageSpaceStatusAVAILABLE, storage.SpaceStatus)
			}
		}
	})

	for _, testCase := range []struct {
		name           string
		usedPercents   []float64
		expectedStatus apiclient.StorageFullForecastStatus
	}{
		{
			name:           "keeps collecting with fewer than seven days",
			usedPercents:   []float64{10, 20, 30},
			expectedStatus: apiclient.StorageFullForecastStatusCOLLECTING,
		},
		{
			name:           "reports not filling up when usage falls",
			usedPercents:   []float64{80, 70, 60, 50, 40, 30, 20, 10},
			expectedStatus: apiclient.StorageFullForecastStatusNOTFILLINGUP,
		},
		{
			name:           "reports not filling up when the storage would take decades to fill",
			usedPercents:   []float64{10, 10.008, 10.016, 10.024, 10.032, 10.04, 10.048, 10.056},
			expectedStatus: apiclient.StorageFullForecastStatusNOTFILLINGUP,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			tm.insertSpaceSamples(t, tm.createLocalStorage(t), testCase.usedPercents...)

			forecast := getDashboardStorages(t, tm.owner, tm.workspaceID).Storages[0].FullForecast

			assert.Equal(t, testCase.expectedStatus, forecast.Status)
			assert.Equal(t, len(testCase.usedPercents), forecast.SampleCount)
			assert.Equal(t, 7, forecast.RequiredSampleCount)
			assert.Nil(t, forecast.EstimatedFullAt)
		})
	}

	t.Run("extends the trend to the full date when usage rises steadily", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		// One percent a day from 73 to 80 leaves twenty days.
		tm.insertSpaceSamples(t, tm.createLocalStorage(t), 73, 74, 75, 76, 77, 78, 79, 80)

		forecast := getDashboardStorages(t, tm.owner, tm.workspaceID).Storages[0].FullForecast

		assert.Equal(t, apiclient.StorageFullForecastStatusFILLINGUP, forecast.Status)
		require.NotNil(t, forecast.EstimatedFullAt)
		assert.WithinDuration(t, tm.app.Clock.Now().AddDate(0, 0, 20), *forecast.EstimatedFullAt, time.Minute)
	})
}

func TestStorageSpaceSampling(t *testing.T) {
	t.Parallel()

	t.Run("records one sample a day when the job runs every hour", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		startOfDay := tm.app.Clock.Now().Truncate(24*time.Hour).AddDate(0, 0, 1)
		tm.app.Clock.Set(startOfDay)

		tm.app.RunJobPass(t, samplingJobName)
		tm.app.Clock.Set(startOfDay.Add(time.Hour))
		tm.app.RunJobPass(t, samplingJobName)
		assert.Equal(t, 1, countSamples(t, tm, storageID))

		tm.app.Clock.Set(startOfDay.AddDate(0, 0, 1))
		tm.app.RunJobPass(t, samplingJobName)
		assert.Equal(t, 2, countSamples(t, tm, storageID))
	})

	t.Run("deletes the samples after ninety days", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		tm.app.RunJobPass(t, samplingJobName)

		tm.app.Clock.Advance(91 * 24 * time.Hour)
		tm.app.RunJobPass(t, samplingJobName)

		assert.Equal(t, 1, countSamples(t, tm, storageID))
	})

	t.Run("lets a storage with samples be deleted", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storageID := tm.createLocalStorage(t)
		tm.app.RunJobPass(t, samplingJobName)

		response, err := tm.owner.Client.DeleteStorageWithResponse(t.Context(), storageID, nil)

		require.NoError(t, err)
		assert.Equal(t, 204, response.StatusCode(), "%s", response.Body)
	})
}

func countSamples(t *testing.T, tm team, storageID uuid.UUID) int {
	t.Helper()

	var count int
	tm.app.QuerySQL(t, &count, "SELECT count(*) FROM storages_space_samples WHERE storage_id = ?", storageID)

	return count
}

func createFtpStorage(t *testing.T, tm team) uuid.UUID {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromFtpStorageSettings(apiclient.FtpStorageSettings{
		Type: apiclient.FtpStorageSettingsTypeFTP, Host: "ftp.invalid", Port: 21,
		Username: "backup", Password: new("password"), IsSsl: false, IsSkipTlsVerify: false,
	}))

	return apptest.CreateStorage(t, tm.owner, tm.workspaceID, settings).Id
}

func createUnreachableSftpStorage(t *testing.T, tm team) uuid.UUID {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromSftpStorageSettings(apiclient.SftpStorageSettings{
		Type: apiclient.SftpStorageSettingsTypeSFTP, Host: "sftp.invalid", Port: 22,
		Username: "backup", Password: new("password"), IsSkipHostKeyVerify: true,
		AuthMethods: []apiclient.SftpAuthMethod{apiclient.SftpAuthMethodPASSWORD},
	}))

	return apptest.CreateStorage(t, tm.owner, tm.workspaceID, settings).Id
}
