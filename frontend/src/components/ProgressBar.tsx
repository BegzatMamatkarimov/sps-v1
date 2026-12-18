import { cn } from '@/lib/utils'

type Tone = 'brand' | 'success' | 'warning' | 'danger'

const FILL: Record<Tone, string> = {
  brand: 'bg-brand',
  success: 'bg-success',
  warning: 'bg-warning',
  danger: 'bg-danger',
}

interface ProgressBarProps {
  /** 0..100 */
  value: number
  tone?: Tone
  /** Accessible name; the visible percentage is rendered next to the bar by the caller. */
  label: string
  className?: string
}

/** Thin progress bar (4px). */
export function ProgressBar({ value, tone = 'brand', label, className }: ProgressBarProps) {
  const clamped = Math.max(0, Math.min(100, value))
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(clamped)}
      className={cn('bg-muted h-1 w-full overflow-hidden rounded-full', className)}
    >
      <div className={cn('h-full rounded-full', FILL[tone])} style={{ width: `${clamped}%` }} />
    </div>
  )
}
