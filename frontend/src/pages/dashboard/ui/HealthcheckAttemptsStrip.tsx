import { Tooltip } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import { HEALTH_STATUS_LABEL_KEYS, HealthStatus } from '@/entities/databases';
import type { DashboardDatabase } from '@/pages/dashboard/model/DashboardDatabase';
import { useLocale } from '@/shared/i18n';

interface Props {
  attempts: DashboardDatabase['recentHealthcheckAttempts'];
}

export const HealthcheckAttemptsStrip = ({ attempts }: Props) => {
  const { t } = useTranslation();
  const { formatDateTimeWithRelativeTime } = useLocale();

  return (
    <div className="flex flex-wrap gap-1">
      {attempts.map((attempt) => (
        <Tooltip
          key={attempt.createdAt}
          label={formatDateTimeWithRelativeTime(attempt.createdAt)}
          events={{ hover: true, focus: true, touch: true }}
        >
          <span
            role="img"
            aria-label={t(HEALTH_STATUS_LABEL_KEYS[attempt.status])}
            className={`h-2 w-2 rounded-[2px] ${
              attempt.status === HealthStatus.AVAILABLE ? 'bg-success-fill' : 'bg-danger'
            }`}
          />
        </Tooltip>
      ))}
    </div>
  );
};
