import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { useReviews } from '@/api/advisor'
import type { Achievement } from '@/api/achievements.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { DASH, formatDate } from '@/lib/format'

const SHOWN = 5

/** The five oldest achievements waiting for a decision, with a link to the whole inbox. */
export function WaitingCard() {
  const { t } = useTranslation(['advisor', 'enums'])
  const query = useReviews('PENDING')
  const columns: Column<Achievement>[] = [
    {
      key: 'student',
      header: t('advisor:waiting.columns.student'),
      cell: (a) => a.studentName ?? DASH,
    },
    { key: 'title', header: t('advisor:waiting.columns.title'), cell: (a) => a.title },
    {
      key: 'type',
      header: t('advisor:waiting.columns.type'),
      cell: (a) => t(`enums:achievementType.${a.type}`),
    },
    { key: 'date', header: t('advisor:waiting.columns.date'), cell: (a) => formatDate(a.date) },
  ]
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <h2 className="text-section-title">{t('advisor:waiting.title')}</h2>
        <Link
          to="/advisor/reviews"
          className="text-brand inline-flex min-h-10 items-center text-sm hover:underline"
        >
          {t('advisor:waiting.all')}
        </Link>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={query.data?.items.slice(0, SHOWN)}
          getRowId={(a) => a.id}
          isLoading={query.isPending}
          isError={query.isError}
          onRetry={() => void query.refetch()}
          empty={{ title: t('advisor:waiting.empty') }}
          hidePagination
          pageSize={SHOWN}
        />
      </CardContent>
    </Card>
  )
}
