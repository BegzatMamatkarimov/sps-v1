import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { useEvents } from '@/api/events'
import { EmptyState } from '@/components/EmptyState'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { isDeadlineSoon } from '@/features/events/deadline'
import { formatDate } from '@/lib/format'
import { cn } from '@/lib/utils'

/** The three nearest events. */
export function UpcomingEventsCard() {
  const { t } = useTranslation(['student', 'events']) // the deadline text lives in the events namespace
  const query = useEvents({ when: 'upcoming' })
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <h2 className="text-section-title">{t('events.title')}</h2>
        <Link
          to="/student/events"
          className="text-brand inline-flex min-h-10 items-center text-sm hover:underline"
        >
          {t('events.all')}
        </Link>
      </CardHeader>
      <CardContent>
        <QueryBoundary
          query={query}
          skeleton={<Skeleton className="h-40 w-full" />}
          isEmpty={(items) => items.length === 0}
          empty={<EmptyState title={t('events.empty')} />}
        >
          {(items) => (
            <ul className="divide-y">
              {items.slice(0, 3).map((e) => (
                <li key={e.id} className="flex flex-col gap-1 py-3 first:pt-0 last:pb-0">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium">{e.title}</span>
                    <Badge variant="muted">{t(`enums:eventType.${e.type}`)}</Badge>
                  </div>
                  <span className="text-caption">
                    {formatDate(e.startDate)}
                    {e.startDate !== e.endDate && ` – ${formatDate(e.endDate)}`}
                  </span>
                  {e.registrationDeadline && (
                    <span
                      className={cn(
                        'text-caption',
                        isDeadlineSoon(e.registrationDeadline) && 'text-warning font-medium',
                      )}
                    >
                      {t('events:catalog.deadline', { date: formatDate(e.registrationDeadline) })}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          )}
        </QueryBoundary>
      </CardContent>
    </Card>
  )
}
