import { MinusIcon, TrendingDownIcon, TrendingUpIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useCountUp } from '@/lib/useCountUp'
import { cn } from '@/lib/utils'

export interface StatTrend {
  direction: 'up' | 'down' | 'flat'
  /** Already translated, e.g. "+0.12 since last semester". */
  label: string
  /** The change is bad news although the number went up (e.g. absences). */
  inverted?: boolean
}

interface StatCardProps {
  label: string
  value: ReactNode
  /** Counts up to this number on mount (instead of `value`), formatted by `format`; reduced motion shows it at once. */
  animateTo?: number
  format?: (n: number) => string
  /** The one hero number of a page gets the accent gradient. */
  hero?: boolean
  /** Delta with an icon and a text, never colour alone. */
  trend?: StatTrend
  /** Delta or sub-line in caption style. */
  sub?: ReactNode
  /** The whole card becomes a link when it leads to a detail page. */
  to?: string
  className?: string
}

const TREND_ICON = { up: TrendingUpIcon, down: TrendingDownIcon, flat: MinusIcon }

function Trend({ trend }: { trend: StatTrend }) {
  const Icon = TREND_ICON[trend.direction]
  const good = trend.direction === 'flat' ? null : (trend.direction === 'up') !== !!trend.inverted
  return (
    <div
      data-trend={trend.direction}
      className={cn(
        'mt-1 flex items-center gap-1 text-xs font-medium',
        good === null ? 'text-muted-foreground' : good ? 'text-success' : 'text-danger',
      )}
    >
      <Icon className="size-3.5" aria-hidden />
      {trend.label}
    </div>
  )
}

export function StatCard({
  label,
  value,
  animateTo,
  format,
  hero,
  trend,
  sub,
  to,
  className,
}: StatCardProps) {
  const counted = useCountUp(animateTo)
  const shown =
    animateTo !== undefined && counted !== undefined ? (format ?? String)(counted) : value
  const body = (
    <>
      <div className="text-caption">{label}</div>
      <div className={cn('text-stat mt-1', hero && 'gradient-text w-fit')}>{shown}</div>
      {trend && <Trend trend={trend} />}
      {sub && <div className="text-caption mt-1">{sub}</div>}
    </>
  )
  const base = 'block rounded-lg border bg-surface p-5 shadow-elevation-1'
  if (to) {
    return (
      <Link
        to={to}
        className={cn(
          base,
          'transition-[background-color,box-shadow] duration-(--duration-fast) hover:bg-surface-2 hover:shadow-elevation-2',
          className,
        )}
      >
        {body}
      </Link>
    )
  }
  return <div className={cn(base, className)}>{body}</div>
}
