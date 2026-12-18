import type { DashboardStorage } from '@/pages/dashboard/model/DashboardStorage';

export const getUsedPercent = ({ space }: DashboardStorage): number | undefined =>
  space && space.totalBytes > 0 ? (space.usedBytes / space.totalBytes) * 100 : undefined;
