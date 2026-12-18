import { Loader } from '@mantine/core';

import type { Workspace } from '@/entities/workspaces';
import { useDashboard } from '@/pages/dashboard/lib/useDashboard';
import { DashboardDatabases } from '@/pages/dashboard/ui/DashboardDatabases';
import { DashboardStoragesPanel } from '@/pages/dashboard/ui/DashboardStoragesPanel';
import { DashboardTiles } from '@/pages/dashboard/ui/DashboardTiles';
import { LoadFailure } from '@/shared/ui';

interface Props {
  workspace: Workspace;
  isInstanceAdmin: boolean;
  onUnavailable: (workspaceId: string) => void;
}

export const DashboardPage = ({ workspace, isInstanceAdmin, onUnavailable }: Props) => {
  const {
    dashboardQuery,
    storagesQuery,
    installationTotals,
    installationStorageTotals,
    refreshStorages,
  } = useDashboard({ workspaceId: workspace.id, isInstanceAdmin, onUnavailable });
  const dashboard = dashboardQuery.data;

  if (dashboardQuery.isLoading)
    return (
      <div className="flex flex-1 items-center justify-center">
        <Loader role="status" />
      </div>
    );

  return (
    <div className="min-h-0 min-w-0 flex-1 space-y-2 overflow-y-auto md:space-y-3">
      {dashboardQuery.error !== null && (
        <LoadFailure error={dashboardQuery.error} onRetry={() => void dashboardQuery.refetch()} />
      )}
      {dashboard && (
        <>
          <DashboardTiles
            totals={dashboard.totals}
            storages={storagesQuery.data}
            installationTotals={installationTotals}
            installationStorageTotals={installationStorageTotals}
          />
          <DashboardStoragesPanel
            storages={storagesQuery.data?.storages}
            error={storagesQuery.error}
            isFetching={storagesQuery.isFetching}
            onRefresh={refreshStorages}
          />
          <DashboardDatabases workspaceId={workspace.id} databases={dashboard.databases} />
        </>
      )}
    </div>
  );
};
