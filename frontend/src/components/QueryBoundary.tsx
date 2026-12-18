import type { UseQueryResult } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import { ErrorState } from './ErrorState'

interface QueryBoundaryProps<T> {
  query: UseQueryResult<T>
  /** Skeleton shaped like the final layout; a generic block when omitted. */
  skeleton?: ReactNode
  /** Rendered instead of `children` when this returns true for the loaded data. */
  isEmpty?: (data: T) => boolean
  empty?: ReactNode
  children: (data: T) => ReactNode
}

/** The four states of a data view: loading (skeleton), empty, error (retry), data. */
export function QueryBoundary<T>({
  query,
  skeleton,
  isEmpty,
  empty,
  children,
}: QueryBoundaryProps<T>) {
  if (query.isPending) {
    return <div aria-busy="true">{skeleton ?? <Skeleton className="h-32 w-full" />}</div>
  }
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />
  if (isEmpty?.(query.data)) return <>{empty}</>
  return <>{children(query.data)}</>
}
