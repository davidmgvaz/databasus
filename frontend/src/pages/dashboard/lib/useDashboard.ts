import { useEffect, useEffectEvent } from 'react';

import { dashboardApi } from '@/pages/dashboard/api/dashboardApi';
import { ApiError, useFixedQueryPolling, useSessionQuery } from '@/shared/api';

const REFRESH_INTERVAL_MS = 60_000;

interface DashboardSource {
  workspaceId: string;
  isInstanceAdmin: boolean;
  onUnavailable: (workspaceId: string) => void;
}

export const useDashboard = ({ workspaceId, isInstanceAdmin, onUnavailable }: DashboardSource) => {
  const dashboardQuery = useSessionQuery({
    queryKey: ['dashboard', workspaceId],
    queryFn: (signal) => dashboardApi.getWorkspaceDashboard(workspaceId, { signal }),
  });
  const installationTotalsQuery = useSessionQuery({
    queryKey: ['installation-totals'],
    queryFn: (signal) => dashboardApi.getInstallationTotals({ signal }),
    enabled: isInstanceAdmin,
  });

  // Reading the space of a remote storage can take seconds, so it refreshes only on demand.
  const storagesQuery = useSessionQuery({
    queryKey: ['dashboard-storages', workspaceId],
    queryFn: (signal) => dashboardApi.getStorages(workspaceId, { signal }),
  });
  const installationStorageTotalsQuery = useSessionQuery({
    queryKey: ['installation-storage-totals'],
    queryFn: (signal) => dashboardApi.getInstallationStorageTotals({ signal }),
    enabled: isInstanceAdmin,
  });

  useFixedQueryPolling({ query: dashboardQuery, intervalMs: REFRESH_INTERVAL_MS });
  useFixedQueryPolling({
    query: installationTotalsQuery,
    intervalMs: REFRESH_INTERVAL_MS,
    isEnabled: isInstanceAdmin,
  });

  const reportUnavailable = useEffectEvent(() => onUnavailable(workspaceId));
  const isUnavailable =
    dashboardQuery.error instanceof ApiError &&
    [403, 404].includes(dashboardQuery.error.status ?? 0);

  useEffect(() => {
    if (isUnavailable) reportUnavailable();
  }, [isUnavailable, dashboardQuery.error]);

  return {
    dashboardQuery,
    storagesQuery,
    installationTotals: installationTotalsQuery.data,
    installationStorageTotals: installationStorageTotalsQuery.data,
    refreshStorages: () => {
      void storagesQuery.refetch();
      if (isInstanceAdmin) void installationStorageTotalsQuery.refetch();
    },
  };
};
