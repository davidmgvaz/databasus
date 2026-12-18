// @vitest-environment happy-dom
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import type { Workspace } from '@/entities/workspaces';
import { DashboardPage } from '@/pages/dashboard';
import type { DashboardDatabase } from '@/pages/dashboard/model/DashboardDatabase';
import type { DashboardStorage } from '@/pages/dashboard/model/DashboardStorage';
import { activateSession } from '@/shared/auth';
import { DICTIONARIES, SUPPORTED_LOCALES } from '@/shared/i18n';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const server = setUpMockApi();

const GIGABYTE = 1024 ** 3;

const workspace: Workspace = {
  id: 'team',
  name: 'Team',
  currentUserRole: 'WORKSPACE_VIEWER',
  createdAt: '2026-10-01T00:00:00Z',
};

const ordersDatabase: DashboardDatabase = {
  id: 'orders',
  name: 'Orders',
  type: 'POSTGRES_LOGICAL',
  healthStatus: 'AVAILABLE',
  lastBackupTime: '2026-12-01T10:00:00Z',
  storages: [
    { id: 'disk', name: 'Main disk', type: 'LOCAL' },
    { id: 'bucket', name: 'Offsite', type: 'S3' },
  ],
  backupsCount: 5,
  completedBackupsCount: 3,
  failedBackupsCount: 1,
  meanBackupSizeMb: 100,
  totalStoredSizeMb: 2048,
  recentHealthcheckAttempts: [
    { status: 'UNAVAILABLE', createdAt: '2026-12-01T10:01:00Z' },
    { status: 'AVAILABLE', createdAt: '2026-12-01T10:00:00Z' },
  ],
};

const archiveDatabase: DashboardDatabase = {
  id: 'archive',
  name: 'Archive',
  type: 'FILES',
  storages: [],
  backupsCount: 9,
  completedBackupsCount: 9,
  failedBackupsCount: 0,
  totalStoredSizeMb: 0,
  recentHealthcheckAttempts: [],
};

const diskStorage: DashboardStorage = {
  id: 'disk',
  name: 'Main disk',
  type: 'LOCAL',
  databasesCount: 1,
  storedSizeMb: 1024,
  spaceStatus: 'AVAILABLE',
  space: { totalBytes: 100 * GIGABYTE, usedBytes: 95 * GIGABYTE, freeBytes: 5 * GIGABYTE },
  fullForecast: { status: 'COLLECTING', sampleCount: 3, requiredSampleCount: 7 },
};

const openDashboard = ({
  databases = [ordersDatabase, archiveDatabase],
  storages = [diskStorage],
  isInstanceAdmin = false,
  locale = 'en' as const,
} = {}) => {
  activateSession({ userId: 'viewer' });

  server.use(
    mockApi.get('/dashboards/{workspaceId}', 200, {
      databases,
      totals: { databasesCount: databases.length, backupsCount: 14, totalStoredSizeMb: 2048 },
    }),
    mockApi.get('/dashboards/{workspaceId}/storages', 200, {
      storages,
      freeSpaceBytes: 5 * GIGABYTE,
    }),
  );

  if (isInstanceAdmin)
    server.use(
      mockApi.get('/installation-totals', 200, {
        databasesCount: 40,
        backupsCount: 900,
        totalStoredSizeMb: 10240,
      }),
      mockApi.get('/installation-storage-totals', 200, { freeSpaceBytes: 7 * GIGABYTE }),
    );

  const onUnavailable = vi.fn();

  return {
    onUnavailable,
    ...renderScreen(
      <DashboardPage
        workspace={workspace}
        isInstanceAdmin={isInstanceAdmin}
        onUnavailable={onUnavailable}
      />,
      { locale },
    ),
  };
};

const getRowOf = (name: string) => screen.getByText(name).closest('tr') as HTMLElement;

describe('DashboardPage', () => {
  it('shows the backups, checks and storages of each database', async () => {
    openDashboard();

    const ordersLink = await screen.findByRole('link', { name: 'Orders' });
    expect(ordersLink.getAttribute('href')).toBe('/workspaces/team/databases/orders/backups');

    const ordersRow = within(getRowOf('Orders'));
    expect(ordersRow.getByText('Successful: 3')).toBeTruthy();
    expect(ordersRow.getByText('Failed: 1')).toBeTruthy();
    expect(ordersRow.getByText('100 MB')).toBeTruthy();
    expect(ordersRow.getByText('2 GB')).toBeTruthy();
    expect(ordersRow.getByText('Offsite')).toBeTruthy();
    expect(ordersRow.getAllByRole('img', { name: /available/i })).toHaveLength(2);

    expect(within(getRowOf('Archive')).getByText('No backups yet')).toBeTruthy();
  });

  it('shows the space of a storage and how many days of data are missing', async () => {
    openDashboard();

    const usage = await screen.findByText('95%');
    const storageRow = within(usage.closest('tr') as HTMLElement);

    expect(storageRow.getByText('5 GB')).toBeTruthy();
    expect(storageRow.getByText('Collecting data: 3/7 days')).toBeTruthy();
  });

  it('keeps the readable storages when another one cannot be read', async () => {
    openDashboard({
      storages: [
        diskStorage,
        {
          ...diskStorage,
          id: 'remote',
          name: 'Remote',
          type: 'SFTP',
          spaceStatus: 'ERROR',
          space: undefined,
          spaceErrorMessage: 'connection refused',
        },
      ],
    });

    expect(await screen.findByText('Could not read space')).toBeTruthy();
    expect(screen.getByText('95%')).toBeTruthy();
  });

  it('compares the workspace with the installation for an instance admin', async () => {
    openDashboard({ isInstanceAdmin: true });

    expect(await screen.findByText('2 / 40')).toBeTruthy();
    expect(await screen.findByText('5 GB / 7 GB')).toBeTruthy();
  });

  it('sorts the databases by a pressed column and back to the original order', async () => {
    const { user } = openDashboard();
    await screen.findByRole('link', { name: 'Orders' });
    const getNames = () => screen.getAllByRole('link').map((link) => link.textContent);
    const backupsHeader = screen.getByRole('button', { name: 'Backups' });

    await user.click(backupsHeader);
    expect(getNames()).toEqual(['Orders', 'Archive']);

    await user.click(backupsHeader);
    expect(getNames()).toEqual(['Archive', 'Orders']);

    await user.click(backupsHeader);
    expect(getNames()).toEqual(['Orders', 'Archive']);
  });

  it('remembers that the storages are collapsed', async () => {
    const { user, unmount } = openDashboard();
    await user.click(await screen.findByRole('button', { name: 'Storages' }));
    unmount();

    openDashboard();

    const toggle = await screen.findByRole('button', { name: 'Storages' });
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
  });

  it('shows the databases and offers a retry when the storages fail to load', async () => {
    const { user } = openDashboard();
    server.use(
      mockApi.get('/dashboards/{workspaceId}/storages', 500, buildProblem('internal', 500)),
    );

    const retry = await screen.findByRole('button', { name: 'Retry' });
    expect(screen.getByRole('link', { name: 'Orders' })).toBeTruthy();

    server.use(mockApi.get('/dashboards/{workspaceId}/storages', 200, { storages: [diskStorage] }));
    await user.click(retry);

    expect(await screen.findByText('95%')).toBeTruthy();
  });

  it('reports the workspace when the user no longer has access', async () => {
    const { onUnavailable } = openDashboard();
    server.use(
      mockApi.get('/dashboards/{workspaceId}', 404, buildProblem('not_found', 404)),
      mockApi.get('/dashboards/{workspaceId}/storages', 404, buildProblem('not_found', 404)),
    );

    await waitFor(() => expect(onUnavailable).toHaveBeenCalledWith('team'));
  });

  it.each(SUPPORTED_LOCALES)('renders its titles in %s', async (locale) => {
    openDashboard({ locale: locale as 'en' });

    expect(
      await screen.findByRole('heading', { name: DICTIONARIES[locale].dashboard.list.title }),
    ).toBeTruthy();
  });
});
