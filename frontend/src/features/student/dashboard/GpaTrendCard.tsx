import { useTranslation } from 'react-i18next'
import { useGpaTrend } from '@/api/student'
import { GpaTrendChart } from './GpaTrendChart'
import { EmptyState } from '@/components/EmptyState'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

/** Line chart of the GPA of every completed semester. */
export function GpaTrendCard() {
  const { t } = useTranslation('student')
  const query = useGpaTrend()
  return (
    <Card className="lg:col-span-2">
      <CardHeader>
        <h2 className="text-section-title">{t('trend.title')}</h2>
      </CardHeader>
      <CardContent>
        <QueryBoundary
          query={query}
          skeleton={<Skeleton className="h-60 w-full" />}
          isEmpty={(d) => d.items.length === 0}
          empty={<EmptyState title={t('trend.emptyTitle')} description={t('trend.empty')} />}
        >
          {(data) => <GpaTrendChart items={data.items} />}
        </QueryBoundary>
      </CardContent>
    </Card>
  )
}
