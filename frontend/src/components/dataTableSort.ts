import { useMemo, useState } from 'react'

export type SortValue = string | number | null | undefined
export type Sort = { key: string; dir: 'asc' | 'desc' } | null

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })

function compare(a: SortValue, b: SortValue) {
  if (a == null && b == null) return 0
  if (a == null) return 1 // missing values go last
  if (b == null) return -1
  return typeof a === 'number' && typeof b === 'number'
    ? a - b
    : collator.compare(String(a), String(b))
}

interface SortableColumn<T> {
  key: string
  sortValue?: (row: T) => SortValue
}

/** Client-side sorting: asc → desc → original order. */
export function useSortedRows<T>(rows: T[] | undefined, columns: SortableColumn<T>[]) {
  const [sort, setSort] = useState<Sort>(null)
  const sorted = useMemo(() => {
    const col = columns.find((c) => c.key === sort?.key)
    if (!rows || !col?.sortValue || !sort) return rows ?? []
    const get = col.sortValue
    const sign = sort.dir === 'asc' ? 1 : -1
    return [...rows].sort((x, y) => sign * compare(get(x), get(y)))
  }, [rows, columns, sort])

  function toggle(key: string) {
    setSort((s) =>
      s?.key !== key ? { key, dir: 'asc' } : s.dir === 'asc' ? { key, dir: 'desc' } : null,
    )
  }
  return { sorted, sort, toggle }
}
