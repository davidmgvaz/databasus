import { Info } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { formatMegabytes } from '@/pages/dashboard/lib/formatMegabytes';
import type { DashboardStorages } from '@/pages/dashboard/model/DashboardStorages';
import type { DashboardTotals } from '@/pages/dashboard/model/DashboardTotals';
import type { InstallationStorageTotals } from '@/pages/dashboard/model/InstallationStorageTotals';
import { HintedText } from '@/pages/dashboard/ui/HintedText';
import { useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';

interface Props {
  totals: DashboardTotals;
  storages?: DashboardStorages;
  installationTotals?: DashboardTotals;
  installationStorageTotals?: InstallationStorageTotals;
}

interface Tile {
  key: string;
  label: string;
  workspaceValue: string;
  installationValue?: string;
  hint?: string;
}

const NO_VALUE = '-';

export const DashboardTiles = ({
  totals,
  storages,
  installationTotals,
  installationStorageTotals,
}: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  const formatFreeSpace = (freeSpaceBytes?: number) =>
    freeSpaceBytes === undefined ? NO_VALUE : formatBytes(freeSpaceBytes, formatNumber);

  const tiles: Tile[] = [
    {
      key: 'databases',
      label: t('dashboard.tiles.databases'),
      workspaceValue: formatNumber(totals.databasesCount),
      installationValue: installationTotals && formatNumber(installationTotals.databasesCount),
    },
    {
      key: 'backups',
      label: t('dashboard.tiles.backups'),
      workspaceValue: formatNumber(totals.backupsCount),
      installationValue: installationTotals && formatNumber(installationTotals.backupsCount),
    },
    {
      key: 'backups-size',
      label: t('dashboard.tiles.backupsSize'),
      workspaceValue: formatMegabytes(totals.totalStoredSizeMb, formatNumber),
      installationValue:
        installationTotals && formatMegabytes(installationTotals.totalStoredSizeMb, formatNumber),
      hint: t('dashboard.tiles.backupsSizeHint'),
    },
    {
      key: 'space-left',
      label: t('dashboard.tiles.spaceLeft'),
      workspaceValue: formatFreeSpace(storages?.freeSpaceBytes),
      installationValue:
        installationStorageTotals && formatFreeSpace(installationStorageTotals.freeSpaceBytes),
      hint: t('dashboard.tiles.spaceLeftHint'),
    },
  ];

  return (
    <dl className="grid grid-cols-2 gap-2 md:grid-cols-4 md:gap-3">
      {tiles.map((tile) => (
        <div key={tile.key} className="rounded bg-surface p-3 shadow md:p-4">
          <dt className="text-xs text-muted">
            {tile.hint ? (
              <HintedText hint={tile.hint} className="inline-flex items-center gap-1">
                {tile.label}
                <Info size={12} aria-hidden />
              </HintedText>
            ) : (
              tile.label
            )}
          </dt>
          <dd className="mt-1 text-xl font-bold">
            {tile.installationValue === undefined
              ? tile.workspaceValue
              : t('dashboard.tiles.workspaceOfInstallation', {
                  workspaceValue: tile.workspaceValue,
                  installationValue: tile.installationValue,
                })}
          </dd>
          {tile.installationValue !== undefined && (
            <dd className="mt-1 text-xs text-muted">
              {t('dashboard.tiles.workspaceOfInstallationHint')}
            </dd>
          )}
        </div>
      ))}
    </dl>
  );
};
