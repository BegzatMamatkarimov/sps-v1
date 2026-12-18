import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table'
import { cn } from '@/lib/utils'
import { DataTableHeadCell } from './DataTableHeadCell'
import { DataTablePagination } from './DataTablePagination'
import { useSortedRows, type SortValue } from './dataTableSort'
import { EmptyState } from './EmptyState'
import { ErrorState } from './ErrorState'

export interface Column<T> {
  key: string
  header: string
  cell: (row: T) => ReactNode
  /** Makes the header sortable (client-side). */
  sortValue?: (row: T) => SortValue
  /** Numeric columns are right-aligned. */
  align?: 'left' | 'right'
}

interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[] | undefined
  getRowId: (row: T) => string
  isLoading?: boolean
  isError?: boolean
  onRetry?: () => void
  empty?: { title: string; description?: string; action?: ReactNode }
  pageSize?: number
  /** Server-side paging: pass `page`, `total` and `onPageChange` and give only the current page in `rows`. */
  page?: number
  total?: number
  onPageChange?: (page: number) => void
  onRowClick?: (row: T) => void
  /** Extra classes for a row, e.g. to highlight the caller's own row. */
  rowClassName?: (row: T) => string | undefined
  /** Hide the range footer, e.g. in a compact dashboard card. */
  hidePagination?: boolean
  /** Row height: comfortable 44px (default) or compact 36px for long lists. */
  density?: 'comfortable' | 'compact'
}

/** Table with built-in loading, empty and error states, client-side sorting and paging. */
export function DataTable<T>({
  columns,
  rows,
  getRowId,
  isLoading,
  isError,
  onRetry,
  empty,
  pageSize = 20,
  page: controlledPage,
  total: controlledTotal,
  onPageChange,
  onRowClick,
  rowClassName,
  hidePagination,
  density = 'comfortable',
}: DataTableProps<T>) {
  const { t } = useTranslation()
  const [page, setPage] = useState(1)
  const { sorted, sort, toggle } = useSortedRows(rows, columns)

  if (isError) return <ErrorState onRetry={onRetry} />
  if (!isLoading && sorted.length === 0) {
    return (
      <EmptyState
        title={empty?.title ?? t('common:table.empty')}
        description={empty?.description}
        action={empty?.action}
      />
    )
  }

  const controlled = onPageChange !== undefined
  const total = controlled ? (controlledTotal ?? sorted.length) : sorted.length
  const lastPage = Math.max(1, Math.ceil(total / pageSize))
  const current = controlled ? (controlledPage ?? 1) : Math.min(page, lastPage)
  const visible = controlled ? sorted : sorted.slice((current - 1) * pageSize, current * pageSize)
  const changePage = onPageChange ?? setPage
  const rowHeight = density === 'compact' ? 'h-9' : 'h-11'

  function toggleSort(key: string) {
    changePage(1)
    toggle(key)
  }

  return (
    <div data-density={density}>
      <Table>
        <TableHeader>
          <TableRow>
            {columns.map((c, i) => (
              <DataTableHeadCell
                key={c.key}
                header={c.header}
                sortable={!!c.sortValue}
                direction={sort?.key === c.key ? sort.dir : null}
                alignRight={c.align === 'right'}
                first={i === 0}
                onSort={() => toggleSort(c.key)}
              />
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {isLoading
            ? Array.from({ length: 5 }, (_, r) => (
                <TableRow key={r} className={rowHeight}>
                  {columns.map((c) => (
                    <TableCell key={c.key}>
                      <Skeleton className="h-4 w-full max-w-32" />
                    </TableCell>
                  ))}
                </TableRow>
              ))
            : visible.map((row) => (
                <TableRow
                  key={getRowId(row)}
                  className={cn(
                    'hover:bg-muted',
                    rowHeight,
                    onRowClick && 'cursor-pointer',
                    rowClassName?.(row),
                  )}
                  onClick={
                    onRowClick
                      ? (e) => {
                          // a button or link inside the row (a badge tooltip) keeps its own click
                          if ((e.target as HTMLElement).closest('button,a')) return
                          onRowClick(row)
                        }
                      : undefined
                  }
                  tabIndex={onRowClick ? 0 : undefined}
                  onKeyDown={
                    onRowClick
                      ? (e) => {
                          if (e.target !== e.currentTarget) return // keys belong to the inner control
                          if (e.key === 'Enter' || e.key === ' ') {
                            e.preventDefault()
                            onRowClick(row)
                          }
                        }
                      : undefined
                  }
                >
                  {columns.map((c, i) => (
                    <TableCell
                      key={c.key}
                      className={cn(
                        c.align === 'right' && 'text-right tabular-nums',
                        i === 0 && 'max-sm:bg-surface max-sm:sticky max-sm:left-0',
                      )}
                    >
                      {c.cell(row)}
                    </TableCell>
                  ))}
                </TableRow>
              ))}
        </TableBody>
      </Table>
      {!isLoading && !hidePagination && total > 0 && (
        <DataTablePagination
          page={current}
          pageSize={pageSize}
          total={total}
          onPageChange={changePage}
        />
      )}
    </div>
  )
}
