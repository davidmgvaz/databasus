import { CircleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';

import {
  HEALTH_STATUS_LABEL_KEYS,
  HealthStatus,
  getDatabaseLogoFromType,
} from '@/entities/databases';
import { getStorageLogoFromType } from '@/entities/storages';
import { formatMegabytes } from '@/pages/dashboard/lib/formatMegabytes';
import type { DashboardColumn } from '@/pages/dashboard/model/DashboardColumn';
import type { DashboardDatabase } from '@/pages/dashboard/model/DashboardDatabase';
import { DashboardTable } from '@/pages/dashboard/ui/DashboardTable';
import { HealthcheckAttemptsStrip } from '@/pages/dashboard/ui/HealthcheckAttemptsStrip';
import { HintedText } from '@/pages/dashboard/ui/HintedText';
import { useLocale } from '@/shared/i18n';
import { getApplicationPath } from '@/shared/navigation';

interface Props {
  workspaceId: string;
  databases: DashboardDatabase[];
}

const NO_VALUE = '-';

const getBackupTimestamp = (database: DashboardDatabase) =>
  database.lastBackupTime ? Date.parse(database.lastBackupTime) : 0;

export const DashboardDatabases = ({ workspaceId, databases }: Props) => {
  const { t } = useTranslation();
  const { formatNumber, formatRelativeTime, formatDateTime } = useLocale();

  const columns: DashboardColumn<DashboardDatabase>[] = [
    {
      key: 'name',
      title: t('dashboard.list.columns.database'),
      compare: (first, second) => first.name.localeCompare(second.name),
      render: (database) => (
        <Link
          to={getApplicationPath({
            section: 'databases',
            workspaceId,
            databaseId: database.id,
            databaseTab: 'backups',
          })}
          className="inline-flex items-center gap-2 font-medium break-all !text-content underline underline-offset-2 hover:!text-accent"
        >
          <img src={getDatabaseLogoFromType(database.type)} alt="" className="h-4 w-4 shrink-0" />
          {database.name}
        </Link>
      ),
    },
    {
      key: 'health-status',
      title: t('common.fields.status'),
      render: (database) =>
        database.healthStatus ? (
          <span
            className={`rounded px-[6px] py-[2px] text-[10px] whitespace-nowrap ${
              database.healthStatus === HealthStatus.AVAILABLE
                ? 'bg-success-fill text-on-success-fill'
                : 'bg-danger text-surface'
            }`}
          >
            {t(HEALTH_STATUS_LABEL_KEYS[database.healthStatus])}
          </span>
        ) : (
          NO_VALUE
        ),
    },
    {
      key: 'healthcheck',
      title: t('dashboard.list.columns.healthcheck'),
      render: (database) =>
        database.recentHealthcheckAttempts.length > 0 ? (
          <HealthcheckAttemptsStrip attempts={database.recentHealthcheckAttempts} />
        ) : (
          NO_VALUE
        ),
    },
    {
      key: 'backups',
      title: t('dashboard.list.columns.backups'),
      compare: (first, second) => first.backupsCount - second.backupsCount,
      render: (database) => (
        <div>
          <div>{formatNumber(database.backupsCount)}</div>
          {database.completedBackupsCount !== database.backupsCount && (
            <div className="text-xs text-muted">
              {t('dashboard.list.successfulBackups', {
                successfulBackupsCount: formatNumber(database.completedBackupsCount),
              })}
            </div>
          )}
          {database.failedBackupsCount > 0 && (
            <div className="text-xs text-danger">
              {t('dashboard.list.failedBackups', {
                failedBackupsCount: formatNumber(database.failedBackupsCount),
              })}
            </div>
          )}
        </div>
      ),
    },
    {
      key: 'mean-size',
      title: t('dashboard.list.columns.meanSize'),
      compare: (first, second) => (first.meanBackupSizeMb ?? 0) - (second.meanBackupSizeMb ?? 0),
      render: (database) =>
        database.meanBackupSizeMb === undefined
          ? NO_VALUE
          : formatMegabytes(database.meanBackupSizeMb, formatNumber),
    },
    {
      key: 'total-size',
      title: t('dashboard.list.columns.totalSize'),
      compare: (first, second) => first.totalStoredSizeMb - second.totalStoredSizeMb,
      render: (database) => formatMegabytes(database.totalStoredSizeMb, formatNumber),
    },
    {
      key: 'last-backup',
      title: t('dashboard.list.columns.lastBackup'),
      compare: (first, second) => getBackupTimestamp(first) - getBackupTimestamp(second),
      render: (database) => (
        <span className="inline-flex items-center gap-1">
          {database.lastBackupTime ? (
            <HintedText hint={formatDateTime(database.lastBackupTime)}>
              {formatRelativeTime(database.lastBackupTime)}
            </HintedText>
          ) : (
            <span className="text-muted">{t('dashboard.list.noBackups')}</span>
          )}
          {database.lastBackupErrorMessage && (
            <HintedText hint={t('databases.card.hasBackupError')} className="text-danger">
              <CircleAlert size={14} role="img" aria-label={t('databases.card.hasBackupError')} />
            </HintedText>
          )}
        </span>
      ),
    },
    {
      key: 'storages',
      title: t('dashboard.list.columns.storage'),
      render: (database) =>
        database.storages.length > 0 ? (
          <ul>
            {database.storages.map((storage) => (
              <li key={storage.id} className="flex items-center gap-1">
                <img
                  src={getStorageLogoFromType(storage.type)}
                  alt=""
                  className="h-4 w-4 shrink-0"
                />
                {storage.name}
              </li>
            ))}
          </ul>
        ) : (
          NO_VALUE
        ),
    },
  ];

  return (
    <section className="rounded bg-surface p-3 shadow md:p-5">
      <h2 className="mb-3 text-lg font-bold md:text-xl">{t('dashboard.list.title')}</h2>

      {databases.length === 0 ? (
        <p className="text-sm text-muted">{t('dashboard.list.empty')}</p>
      ) : (
        <DashboardTable label={t('dashboard.list.title')} columns={columns} rows={databases} />
      )}
    </section>
  );
};
