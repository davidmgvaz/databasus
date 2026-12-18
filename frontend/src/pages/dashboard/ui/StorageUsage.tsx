import { Progress } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { getUsedPercent } from '@/pages/dashboard/lib/getUsedPercent';
import type { DashboardStorage } from '@/pages/dashboard/model/DashboardStorage';
import { HintedText } from '@/pages/dashboard/ui/HintedText';
import { useLocale } from '@/shared/i18n';

interface Props {
  storage: DashboardStorage;
}

const NEARLY_FULL_PERCENT = 90;
const NO_VALUE = '-';

export const StorageUsage = ({ storage }: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  if (storage.spaceStatus === 'UNAVAILABLE')
    return <span className="text-xs text-muted">{t('dashboard.storages.spaceUnavailable')}</span>;

  if (storage.spaceStatus === 'ERROR')
    return (
      <HintedText
        hint={storage.spaceErrorMessage}
        className="inline-flex items-center gap-1 text-xs text-danger"
      >
        <CircleAlert size={14} aria-hidden />
        {t('dashboard.storages.spaceError')}
      </HintedText>
    );

  const usedPercent = getUsedPercent(storage);
  if (usedPercent === undefined) return NO_VALUE;

  return (
    <div className="flex min-w-[120px] items-center gap-2">
      <Progress
        className="flex-1"
        value={usedPercent}
        color={usedPercent >= NEARLY_FULL_PERCENT ? 'danger' : 'accent'}
        aria-label={t('dashboard.storages.columns.usage')}
      />
      <span className="text-xs">
        {formatNumber(usedPercent / 100, { style: 'percent', maximumFractionDigits: 1 })}
      </span>
    </div>
  );
};
