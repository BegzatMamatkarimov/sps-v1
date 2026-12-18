import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useTeacherAtRisk, useTeacherOfferings } from '@/api/teacher'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { SemesterSelect } from '@/components/SemesterSelect'
import { StatCard } from '@/components/StatCard'
import { Skeleton } from '@/components/ui/skeleton'
import { DASH, formatScore } from '@/lib/format'
import { useSemesterParam } from '@/lib/useSemesterParam'
import { AtRiskCard } from './AtRiskCard'
import { OfferingCard } from './OfferingCard'

/** A number of a stat card: a skeleton while loading, a dash when the data could not be loaded. */
function stat(query: { isPending: boolean; isError: boolean }, value: ReactNode) {
  if (query.isPending) return <Skeleton className="h-9 w-16" />
  return query.isError ? DASH : value
}

/** `/teacher`: totals over the teacher's offerings, a card per subject and the students at risk. */
export function TeacherDashboardPage() {
  const { t } = useTranslation('teacher')
  const { semesters, selectedId, semesterId, select } = useSemesterParam()
  const offerings = useTeacherOfferings(semesterId)
  const atRisk = useTeacherAtRisk()
  const items = offerings.data ?? []
  const students = items.reduce((n, o) => n + o.studentCount, 0)
  const graded = items.filter((o) => o.avgTotal !== undefined)
  const gradedCount = graded.reduce((n, o) => n + o.studentCount, 0)
  // approximate: the API gives the mean of each offering, weighted here by its number of students
  const avg =
    gradedCount === 0
      ? undefined
      : graded.reduce((sum, o) => sum + (o.avgTotal ?? 0) * o.studentCount, 0) / gradedCount

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('dashboard.title')}
        actions={<SemesterSelect semesters={semesters} value={selectedId} onChange={select} />}
      />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label={t('stats.offerings')} value={stat(offerings, items.length)} />
        <StatCard label={t('stats.students')} value={stat(offerings, students)} />
        <StatCard label={t('stats.avgTotal')} value={stat(offerings, formatScore(avg))} />
        <StatCard
          label={t('stats.atRisk')}
          value={stat(atRisk, atRisk.data?.length)}
          sub={t('stats.atRiskSub')}
        />
      </div>
      <section aria-labelledby="subjects-title" className="flex flex-col gap-3">
        <h2 id="subjects-title" className="text-section-title">
          {t('dashboard.subjects')}
        </h2>
        {offerings.isPending ? (
          <div aria-busy="true" className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Skeleton className="h-28" />
            <Skeleton className="h-28" />
            <Skeleton className="h-28" />
          </div>
        ) : offerings.isError ? (
          <ErrorState onRetry={() => void offerings.refetch()} />
        ) : items.length === 0 ? (
          <EmptyState title={t('empty.title')} description={t('empty.hint')} />
        ) : (
          <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((o) => (
              <li key={o.id}>
                <OfferingCard offering={o} />
              </li>
            ))}
          </ul>
        )}
      </section>
      <AtRiskCard
        rows={atRisk.data}
        isLoading={atRisk.isPending}
        isError={atRisk.isError}
        onRetry={() => void atRisk.refetch()}
      />
    </div>
  )
}
