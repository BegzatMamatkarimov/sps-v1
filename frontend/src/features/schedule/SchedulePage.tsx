import { CalendarDaysIcon, ChevronLeftIcon, ChevronRightIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMySchedule } from '@/api/schedule'
import { useMe } from '@/api/auth'
import { EmptyState } from '@/components/EmptyState'
import { IconButton } from '@/components/IconButton'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, todayISO } from '@/lib/format'
import { addDays, mondayOf } from '@/lib/week'
import { DayColumns } from './DayColumns'
import { SlotCard } from './SlotCard'

/** `/schedule`: the own week of a student (their group) or a teacher (their offerings). */
export function SchedulePage() {
  const { t } = useTranslation('schedule')
  const role = useMe().data?.role
  const today = todayISO()
  const [weekStart, setWeekStart] = useState(() => mondayOf(today))
  const query = useMySchedule(weekStart)
  const shift = (weeks: number) => setWeekStart((w) => addDays(w, weeks * 7))

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('title')}
        description={t('week', {
          from: formatDate(weekStart),
          to: formatDate(addDays(weekStart, 5)),
        })}
        actions={
          <>
            <IconButton label={t('previousWeek')} onClick={() => shift(-1)}>
              <ChevronLeftIcon />
            </IconButton>
            <Button
              variant="secondary"
              onClick={() => setWeekStart(mondayOf(today))}
              disabled={weekStart === mondayOf(today)}
            >
              {t('thisWeek')}
            </Button>
            <IconButton label={t('nextWeek')} onClick={() => shift(1)}>
              <ChevronRightIcon />
            </IconButton>
          </>
        }
      />
      <QueryBoundary
        query={query}
        skeleton={<Skeleton className="h-64 w-full" />}
        isEmpty={(week) => week.items.length === 0}
        empty={
          <EmptyState
            icon={<CalendarDaysIcon />}
            title={t('empty.title')}
            description={t(role === 'TEACHER' ? 'empty.teacher' : 'empty.student')}
          />
        }
      >
        {(week) => (
          <DayColumns
            slots={week.items}
            weekStart={week.weekStart || weekStart}
            today={today}
            renderSlot={(s) => (
              <SlotCard slot={s} detail={role === 'TEACHER' ? s.group?.name : s.teacher.name} />
            )}
          />
        )}
      </QueryBoundary>
    </div>
  )
}
