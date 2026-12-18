import { ChevronDownIcon, ChevronUpIcon, ChevronsUpDownIcon } from 'lucide-react'
import { TableHead } from '@/components/ui/table'
import { cn } from '@/lib/utils'

interface Props {
  header: string
  sortable: boolean
  direction: 'asc' | 'desc' | null
  alignRight: boolean
  first: boolean
  onSort: () => void
}

export function DataTableHeadCell({
  header,
  sortable,
  direction,
  alignRight,
  first,
  onSort,
}: Props) {
  const Icon =
    direction === 'asc'
      ? ChevronUpIcon
      : direction === 'desc'
        ? ChevronDownIcon
        : ChevronsUpDownIcon
  return (
    <TableHead
      aria-sort={direction ? (direction === 'asc' ? 'ascending' : 'descending') : undefined}
      className={cn(
        'text-label text-muted-foreground h-10',
        alignRight && 'text-right',
        first && 'max-sm:bg-surface max-sm:sticky max-sm:left-0',
      )}
    >
      {sortable ? (
        <button
          type="button"
          className={cn('inline-flex items-center gap-1', alignRight && 'flex-row-reverse')}
          onClick={onSort}
        >
          {header}
          <Icon className="size-3.5" aria-hidden />
        </button>
      ) : (
        header
      )}
    </TableHead>
  )
}
