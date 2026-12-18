import { ArrowDown, ArrowUp } from 'lucide-react';
import { useState } from 'react';

import type { DashboardColumn } from '@/pages/dashboard/model/DashboardColumn';
import { useIsMobile } from '@/shared/hooks';
import tableStyles from '@/shared/ui/nativeTable.module.css';

interface Props<Row> {
  label: string;
  /** The first column names the row. */
  columns: DashboardColumn<Row>[];
  rows: Row[];
}

interface Sorting {
  columnKey: string;
  isDescending: boolean;
}

export const DashboardTable = <Row extends { id: string }>({
  label,
  columns,
  rows,
}: Props<Row>) => {
  const isMobile = useIsMobile();
  const [sorting, setSorting] = useState<Sorting>();

  const compare = columns.find((column) => column.key === sorting?.columnKey)?.compare;
  const sortedRows = compare
    ? [...rows].sort((first, second) =>
        sorting?.isDescending ? compare(second, first) : compare(first, second),
      )
    : rows;

  // The third press returns to the order the server sent.
  const sortBy = (columnKey: string) =>
    setSorting((current) => {
      if (current?.columnKey !== columnKey) return { columnKey, isDescending: false };

      return current.isDescending ? undefined : { columnKey, isDescending: true };
    });

  if (isMobile) {
    const [nameColumn, ...detailColumns] = columns;

    return (
      <ul aria-label={label} className="space-y-2">
        {rows.map((row) => (
          <li key={row.id} className="rounded border border-border p-3">
            {nameColumn?.render(row)}
            <dl className="mt-3 grid grid-cols-2 gap-3">
              {detailColumns.map((column) => (
                <div key={column.key} className="min-w-0">
                  <dt className="text-xs text-muted">{column.title}</dt>
                  <dd className="text-sm break-words">{column.render(row)}</dd>
                </div>
              ))}
            </dl>
          </li>
        ))}
      </ul>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table aria-label={label} className={tableStyles.table}>
        <thead>
          <tr>
            {columns.map((column) => {
              const isSorted = sorting?.columnKey === column.key;
              const SortIcon = sorting?.isDescending ? ArrowDown : ArrowUp;

              return (
                <th
                  key={column.key}
                  aria-sort={
                    isSorted ? (sorting.isDescending ? 'descending' : 'ascending') : undefined
                  }
                >
                  {column.compare ? (
                    <button
                      type="button"
                      className="inline-flex cursor-pointer items-center gap-1"
                      onClick={() => sortBy(column.key)}
                    >
                      {column.title}
                      {isSorted && <SortIcon size={14} aria-hidden />}
                    </button>
                  ) : (
                    column.title
                  )}
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody>
          {sortedRows.map((row) => (
            <tr key={row.id}>
              {columns.map((column) => (
                <td key={column.key}>{column.render(row)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
