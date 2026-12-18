import type { DashboardStorages } from '@/pages/dashboard/model/DashboardStorages';
import type { DashboardTotals } from '@/pages/dashboard/model/DashboardTotals';
import type { InstallationStorageTotals } from '@/pages/dashboard/model/InstallationStorageTotals';
import type { WorkspaceDashboard } from '@/pages/dashboard/model/WorkspaceDashboard';
import type { ReadOptions } from '@/shared/api';
import { getApiClient, requireData } from '@/shared/api';

export const dashboardApi = {
  async getWorkspaceDashboard(
    workspaceId: string,
    options: ReadOptions = {},
  ): Promise<WorkspaceDashboard> {
    return requireData(
      await getApiClient(options).GET('/dashboards/{workspaceId}', {
        params: { path: { workspaceId } },
      }),
    );
  },

  async getStorages(workspaceId: string, options: ReadOptions = {}): Promise<DashboardStorages> {
    return requireData(
      await getApiClient(options).GET('/dashboards/{workspaceId}/storages', {
        params: { path: { workspaceId } },
      }),
    );
  },

  async getInstallationTotals(options: ReadOptions = {}): Promise<DashboardTotals> {
    return requireData(await getApiClient(options).GET('/installation-totals'));
  },

  async getInstallationStorageTotals(
    options: ReadOptions = {},
  ): Promise<InstallationStorageTotals> {
    return requireData(await getApiClient(options).GET('/installation-storage-totals'));
  },
};
