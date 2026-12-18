import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { EventItem } from '@/api/events.types'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { formatDate } from '@/lib/format'
import { cn } from '@/lib/utils'
import { daysUntil, isDeadlineSoon } from './deadline'

/** One event of the student catalog. */
export function EventCard({ event: e }: { event: EventItem }) {
  const { t } = useTranslation('events')
  const soon = isDeadlineSoon(e.registrationDeadline)
  const days = e.registrationDeadline ? daysUntil(e.registrationDeadline) : 0
  const deadlineDate = formatDate(e.registrationDeadline)
  const deadlineText = soon
    ? days === 0
      ? t('catalog.deadlineToday', { date: deadlineDate })
      : t('catalog.deadlineSoon', { date: deadlineDate, days })
    : t('catalog.deadline', { date: deadlineDate })
  return (
    <Card className="h-full gap-3 p-5">
      <div className="flex items-center justify-between gap-2">
        <Badge variant="muted">{t(`enums:eventType.${e.type}`)}</Badge>
        <span className="text-caption">{e.isOnline ? t('format.online') : e.city}</span>
      </div>
      <div>
        <h2 className="text-section-title">{e.title}</h2>
        <p className="text-caption">{e.organizer}</p>
      </div>
      <p className="text-sm">
        {e.startDate === e.endDate
          ? formatDate(e.startDate)
          : `${formatDate(e.startDate)} – ${formatDate(e.endDate)}`}
      </p>
      {e.registrationDeadline && (
        <p
          data-deadline={soon ? 'soon' : 'normal'}
          className={cn('text-sm', soon ? 'text-warning font-medium' : 'text-muted-foreground')}
        >
          {deadlineText}
        </p>
      )}
      {e.tags.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {e.tags.map((tag) => (
            <li key={tag} className="bg-muted rounded-full px-2.5 py-0.5 text-xs">
              {tag}
            </li>
          ))}
        </ul>
      )}
      <div className="mt-auto flex flex-wrap gap-2 pt-2">
        {e.url && (
          <Button asChild variant="secondary" size="sm">
            <a href={e.url} target="_blank" rel="noreferrer">
              {t('catalog.openSite')}
            </a>
          </Button>
        )}
        <Button asChild variant="ghost" size="sm">
          <Link to={`/student/achievements/new?eventId=${e.id}`}>{t('catalog.tookPart')}</Link>
        </Button>
      </div>
    </Card>
  )
}
