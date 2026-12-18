import { formatBytes } from '@/shared/lib';

const BYTES_IN_MB = 1024 * 1024;

export const formatMegabytes = (
  sizeMb: number,
  formatNumber: Parameters<typeof formatBytes>[1],
): string => formatBytes(sizeMb * BYTES_IN_MB, formatNumber);
