package dashboard_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

// team is an instance with a workspace owned by a user who is not an instance admin.
type team struct {
	app         *apptest.App
	admin       apptest.Session
	owner       apptest.Session
	workspaceID uuid.UUID
}

func newTeam(t *testing.T) team {
	t.Helper()

	app := apptest.New(t)
	admin := app.CreateAdmin(t)
	owner := app.CreateNonAdminUser(t, admin)

	return team{
		app:         app,
		admin:       admin,
		owner:       owner,
		workspaceID: apptest.CreateWorkspace(t, owner, "Team "+uuid.NewString()[:8]).Id,
	}
}

func (tm team) addViewer(t *testing.T) apptest.Session {
	t.Helper()

	viewer := tm.app.SignUp(t, apptest.NewTestEmail("viewer"))
	apptest.AddWorkspaceMember(
		t, tm.owner, tm.workspaceID, viewer.Email, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
	)

	return viewer
}

func (tm team) createLocalStorage(t *testing.T) uuid.UUID {
	t.Helper()

	return tm.app.CreateLocalStorage(t, tm.owner, tm.workspaceID)
}

func (tm team) insertDatabaseUsingStorage(t *testing.T, storageID uuid.UUID) uuid.UUID {
	t.Helper()

	databaseID := tm.app.InsertDatabase(t, tm.workspaceID)
	tm.app.InsertBackupConfigUsingStorage(t, apptest.StorageUse{DatabaseID: databaseID, StorageID: storageID})

	return databaseID
}

type backupSpec struct {
	DatabaseID uuid.UUID
	StorageID  uuid.UUID
	Status     string
	SizeMb     float64
}

func (tm team) insertBackup(t *testing.T, spec backupSpec) uuid.UUID {
	t.Helper()

	backupID := uuid.New()
	tm.app.InsertLogicalBackupRow(t, apptest.LogicalBackupRow{
		ID:         backupID,
		DatabaseID: spec.DatabaseID,
		StorageID:  spec.StorageID,
		Status:     spec.Status,
		FileName:   "backup-" + backupID.String(),
		CreatedAt:  time.Now().UTC(),
	})
	tm.app.ExecuteSQL(t, "UPDATE backups_logical SET backup_size_mb = ? WHERE id = ?", spec.SizeMb, backupID)

	return backupID
}

// insertSpaceSamples records one sample a day, the last one today, each with a used share in percent.
func (tm team) insertSpaceSamples(t *testing.T, storageID uuid.UUID, usedPercents ...float64) {
	t.Helper()

	const totalBytes = 1_000_000_000

	for index, usedPercent := range usedPercents {
		sampledAt := tm.app.Clock.Now().AddDate(0, 0, index-len(usedPercents)+1)
		usedBytes := int64(usedPercent / 100 * totalBytes)

		tm.app.ExecuteSQL(t, `INSERT INTO storages_space_samples
			(storage_id, sampled_at, sampled_on, total_bytes, used_bytes, free_bytes) VALUES (?, ?, ?, ?, ?, ?)`,
			storageID, sampledAt, sampledAt.UTC().Format(time.DateOnly),
			totalBytes, usedBytes, totalBytes-usedBytes)
	}
}

func getDashboard(t *testing.T, session apptest.Session, workspaceID uuid.UUID) apiclient.WorkspaceDashboard {
	t.Helper()

	response, err := session.Client.GetWorkspaceDashboardWithResponse(t.Context(), workspaceID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)

	return *response.JSON200
}

func getDashboardStorages(t *testing.T, session apptest.Session, workspaceID uuid.UUID) apiclient.DashboardStorages {
	t.Helper()

	response, err := session.Client.GetDashboardStoragesWithResponse(t.Context(), workspaceID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)

	return *response.JSON200
}
