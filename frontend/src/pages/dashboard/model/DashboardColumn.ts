import type { ReactNode } from 'react';

export interface DashboardColumn<Row> {
  key: string;
  title: string;
  render: (row: Row) => ReactNode;
  /** Orders rows ascending. A column without it cannot be sorted. */
  compare?: (first: Row, second: Row) => number;
}
