import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { WEEKDAYS, type ScheduleSlot } from '@/api/schedule.types'
import { formatDate } from '@/lib/format'
import { cn } from '@/lib/utils'
import { dateOfWeekday } from '@/lib/week'

interface Props {
  slots: ScheduleSlot[]
  /** Monday of the shown week; the day headers then carry their dates and `today` can be marked. */
  weekStart?: string
  /** `YYYY-MM-DD` of today, highlighted when it falls into the week. */
  today?: string
  renderSlot: (slot: ScheduleSlot) => ReactNode
  /** Extra control in a day header (the dean's "Add lesson"). */
  dayAction?: (weekday: number) => ReactNode
}

const byTime = (a: ScheduleSlot, b: ScheduleSlot) =>
  a.startsAt.localeCompare(b.startsAt) || a.endsAt.localeCompare(b.endsAt)

/**
 * Monday to Saturday as columns from 768 px and as a plain list of days below it:
 * the same markup, only the grid changes.
 */
export function DayColumns({ slots, weekStart, today, renderSlot, dayAction }: Props) {
  const { t } = useTranslation('schedule')
  return (
    <div className="grid grid-cols-1 gap-3 md:grid-cols-3 2xl:grid-cols-6">
      {WEEKDAYS.map((weekday) => {
        const date = weekStart ? dateOfWeekday(weekStart, weekday) : undefined
        const isToday = date !== undefined && date === today
        const items = slots.filter((s) => s.weekday === weekday).sort(byTime)
        const headingId = `day-${weekday}`
        return (
          <section
            key={weekday}
            aria-labelledby={headingId}
            aria-current={isToday ? 'date' : undefined}
            className={cn(
              'bg-surface flex min-h-24 flex-col gap-2 rounded-lg border p-3',
              isToday && 'border-brand ring-brand/30 ring-2',
            )}
          >
            <header className="flex items-start justify-between gap-2">
              <div>
                <h2 id={headingId} className="text-sm font-semibold">
                  {t(`weekdays.${weekday}`)}
                </h2>
                {date && <p className="text-caption">{formatDate(date)}</p>}
                {isToday && (
                  <span className="bg-brand/12 text-brand mt-1 inline-block rounded-full px-2 py-0.5 text-xs font-medium">
                    {t('today')}
                  </span>
                )}
              </div>
              {dayAction?.(weekday)}
            </header>
            {items.length === 0 ? (
              <p className="text-caption">{t('noLessons')}</p>
            ) : (
              <ul className="flex flex-col gap-2">
                {items.map((s) => (
                  <li key={s.id}>{renderSlot(s)}</li>
                ))}
              </ul>
            )}
          </section>
        )
      })}
    </div>
  )
}
