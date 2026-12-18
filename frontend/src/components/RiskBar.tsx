import { useTranslation } from 'react-i18next'
import type { RiskSplit } from '@/api/staff.types'
import { cn } from '@/lib/utils'

const SEGMENTS = [
  ['low', 'bg-success'],
  ['medium', 'bg-warning'],
  ['high', 'bg-danger'],
] as const

interface Props {
  split: RiskSplit
  /** A thin bar without a legend, for table cells. */
  compact?: boolean
  className?: string
}

/** A stacked horizontal bar: low, medium and high risk counts. Tokens only; the text is in the label. */
export function RiskBar({ split, compact, className }: Props) {
  const { t } = useTranslation()
  const total = split.low + split.medium + split.high
  const label = SEGMENTS.map(([k]) => `${t(`enums:risk.${k.toUpperCase()}`)}: ${split[k]}`).join(
    ', ',
  )
  return (
    <div className={cn('flex flex-col gap-2', className)}>
      <div
        role="img"
        aria-label={label}
        className={cn(
          'bg-muted flex w-full overflow-hidden rounded-full',
          compact ? 'h-2 min-w-24' : 'h-3',
        )}
      >
        {total > 0 &&
          SEGMENTS.map(([k, tone]) =>
            split[k] > 0 ? (
              <div
                key={k}
                className={cn(tone, 'min-w-[3px]')}
                style={{ width: `${(split[k] / total) * 100}%` }}
              />
            ) : null,
          )}
      </div>
      {!compact && (
        <ul className="text-caption flex flex-wrap gap-x-4 gap-y-1">
          {SEGMENTS.map(([k, tone]) => (
            <li key={k} className="inline-flex items-center gap-1.5">
              <span className={cn('size-2 rounded-full', tone)} aria-hidden />
              {t(`enums:risk.${k.toUpperCase()}`)}: {split[k]}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
