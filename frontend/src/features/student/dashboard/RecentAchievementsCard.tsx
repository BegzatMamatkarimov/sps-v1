import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { useAchievements } from '@/api/achievements'
import { StatusBadge, TypeIcon } from '@/components/badges'
import { EmptyState } from '@/components/EmptyState'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/format'

/** The last three achievements with their status, and a button to add one. */
export function RecentAchievementsCard() {
  const { t } = useTranslation('student')
  const query = useAchievements()
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <h2 className="text-section-title">{t('recent.title')}</h2>
        <Link
          to="/student/achievements"
          className="text-brand inline-flex min-h-10 items-center text-sm hover:underline"
        >
          {t('recent.all')}
        </Link>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <QueryBoundary
          query={query}
          skeleton={<Skeleton className="h-40 w-full" />}
          isEmpty={(items) => items.length === 0}
          empty={<EmptyState title={t('recent.empty')} />}
        >
          {(items) => (
            <ul className="divide-y">
              {items.slice(0, 3).map((a) => (
                <li key={a.id}>
                  <Link
                    to={`/student/achievements/${a.id}`}
                    className="flex items-center gap-3 py-3 first:pt-0 last:pb-0"
                  >
                    <TypeIcon type={a.type} className="text-muted-foreground size-4 shrink-0" />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate font-medium">{a.title}</span>
                      <span className="text-caption">{formatDate(a.date)}</span>
                    </span>
                    <StatusBadge status={a.status} />
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </QueryBoundary>
        <Button asChild variant="secondary" className="self-start">
          <Link to="/student/achievements/new">{t('recent.add')}</Link>
        </Button>
      </CardContent>
    </Card>
  )
}
