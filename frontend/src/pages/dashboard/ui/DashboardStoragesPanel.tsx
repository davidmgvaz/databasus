import { ActionIcon, Loader, Tooltip } from '@mantine/core';
import { ChevronDown, ChevronRight, RotateCw } from 'lucide-react';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';

import { STORAGE_TYPE_LABEL_KEYS, getStorageLogoFromType } from '@/entities/storages';
import { formatMegabytes } from '@/pages/dashboard/lib/formatMegabytes';
import { getUsedPercent } from '@/pages/dashboard/lib/getUsedPercent';
import type { DashboardColumn } from '@/pages/dashboard/model/DashboardColumn';
import type { DashboardStorage } from '@/pages/dashboard/model/DashboardStorage';
import { DashboardTable } from '@/pages/dashboard/ui/DashboardTable';
import { StorageFullForecast } from '@/pages/dashboard/ui/StorageFullForecast';
import { StorageUsage } from '@/pages/dashboard/ui/StorageUsage';
import { usePersistentState } from '@/shared/hooks';
import { useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';
import { LoadFailure } from '@/shared/ui';

interface Props {
  storages?: DashboardStorage[];
  error: unknown;
  isFetching: boolean;
  onRefresh: () => void;
}

const EXPANDED_STORAGE_KEY = 'dashboard_storages_expanded';
const NO_VALUE = '-';

export const DashboardStoragesPanel = ({ storages, error, isFetching, onRefresh }: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();
  const contentId = useId();
  const [isExpanded, setIsExpanded] = usePersistentState(EXPANDED_STORAGE_KEY, true);

  const formatSpace = (spaceBytes?: number) =>
    spaceBytes === undefined ? NO_VALUE : formatBytes(spaceBytes, formatNumber);

  const columns: DashboardColumn<DashboardStorage>[] = [
    {
      key: 'name',
      title: t('dashboard.storages.columns.storage'),
      compare: (first, second) => first.name.localeCompare(second.name),
      render: (storage) => (
        <span className="inline-flex items-center gap-2 font-medium break-all">
          <img src={getStorageLogoFromType(storage.type)} alt="" className="h-4 w-4 shrink-0" />
          {storage.name}
        </span>
      ),
    },
    {
      key: 'type',
      title: t('dashboard.storages.columns.type'),
      render: (storage) => t(STORAGE_TYPE_LABEL_KEYS[storage.type]),
    },
    {
      key: 'databases',
      title: t('dashboard.storages.columns.databases'),
      compare: (first, second) => first.databasesCount - second.databasesCount,
      render: (storage) => formatNumber(storage.databasesCount),
    },
    {
      key: 'backups-size',
      title: t('dashboard.storages.columns.backupsSize'),
      compare: (first, second) => first.storedSizeMb - second.storedSizeMb,
      render: (storage) => formatMegabytes(storage.storedSizeMb, formatNumber),
    },
    {
      key: 'used',
      title: t('dashboard.storages.columns.used'),
      render: (storage) => formatSpace(storage.space?.usedBytes),
    },
    {
      key: 'free',
      title: t('dashboard.storages.columns.free'),
      compare: (first, second) => (first.space?.freeBytes ?? 0) - (second.space?.freeBytes ?? 0),
      render: (storage) => formatSpace(storage.space?.freeBytes),
    },
    {
      key: 'total',
      title: t('dashboard.storages.columns.total'),
      render: (storage) => formatSpace(storage.space?.totalBytes),
    },
    {
      key: 'usage',
      title: t('dashboard.storages.columns.usage'),
      compare: (first, second) => (getUsedPercent(first) ?? -1) - (getUsedPercent(second) ?? -1),
      render: (storage) => <StorageUsage storage={storage} />,
    },
    {
      key: 'estimated-full',
      title: t('dashboard.storages.columns.estimatedFull'),
      render: (storage) => <StorageFullForecast forecast={storage.fullForecast} />,
    },
  ];

  return (
    <section className="rounded bg-surface p-3 shadow md:p-5">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-lg font-bold md:text-xl">
          <button
            type="button"
            className="flex cursor-pointer items-center gap-2"
            aria-expanded={isExpanded}
            aria-controls={contentId}
            onClick={() => setIsExpanded(!isExpanded)}
          >
            {isExpanded ? (
              <ChevronDown size={18} aria-hidden />
            ) : (
              <ChevronRight size={18} aria-hidden />
            )}
            {t('dashboard.storages.title')}
          </button>
        </h2>

        <Tooltip label={t('dashboard.storages.refresh')}>
          <ActionIcon
            variant="subtle"
            aria-label={t('dashboard.storages.refresh')}
            loading={isFetching}
            onClick={onRefresh}
          >
            <RotateCw size={16} aria-hidden />
          </ActionIcon>
        </Tooltip>
      </div>

      <div id={contentId} hidden={!isExpanded} className="mt-3 space-y-3">
        {error !== null && <LoadFailure error={error} onRetry={onRefresh} />}
        {storages === undefined ? (
          isFetching && <Loader size="sm" role="status" />
        ) : storages.length === 0 ? (
          <p className="text-sm text-muted">{t('dashboard.storages.empty')}</p>
        ) : (
          <DashboardTable label={t('dashboard.storages.title')} columns={columns} rows={storages} />
        )}
      </div>
    </section>
  );
};
