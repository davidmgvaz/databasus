import { useTranslation } from 'react-i18next';

import type { DashboardStorage } from '@/pages/dashboard/model/DashboardStorage';
import { HintedText } from '@/pages/dashboard/ui/HintedText';
import { useLocale } from '@/shared/i18n';

interface Props {
  forecast: DashboardStorage['fullForecast'];
}

const NO_VALUE = '-';

export const StorageFullForecast = ({ forecast }: Props) => {
  const { t } = useTranslation();
  const { formatNumber, formatRelativeTime, formatDateTime } = useLocale();

  switch (forecast.status) {
    case 'FILLING_UP':
      return forecast.estimatedFullAt ? (
        <HintedText hint={formatDateTime(forecast.estimatedFullAt)}>
          {formatRelativeTime(forecast.estimatedFullAt)}
        </HintedText>
      ) : (
        NO_VALUE
      );
    case 'NOT_FILLING_UP':
      return (
        <span className="text-xs text-muted">{t('dashboard.storages.forecast.notFillingUp')}</span>
      );
    case 'COLLECTING':
      return (
        <HintedText
          hint={t('dashboard.storages.forecast.collectingHint')}
          className="text-xs text-muted"
        >
          {t('dashboard.storages.forecast.collecting', {
            sampleCount: formatNumber(forecast.sampleCount),
            requiredSampleCount: formatNumber(forecast.requiredSampleCount),
          })}
        </HintedText>
      );
    case 'NOT_APPLICABLE':
      return NO_VALUE;
  }
};
