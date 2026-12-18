import { useTranslation } from 'react-i18next'
import { useDeanAnalytics } from '@/api/dean'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { SemesterSelect } from '@/components/SemesterSelect'
import { StatCard } from '@/components/StatCard'
import { Skeleton } from '@/components/ui/skeleton'
import { formatGpa, formatPercent } from '@/lib/format'
import { useSemesterParam } from '@/lib/useSemesterParam'
import { BarCard } from './BarCard'
import { GroupsCard } from './GroupsCard'
import { TopStudentsCard } from './TopStudentsCard'

/** `/dean`: the faculty in numbers. The semester only selects what the grade distribution counts. */
export function DeanAnalyticsPage() {
  const { t } = useTranslation(['dean', 'enums'])
  const { semesters, selectedId, semesterId, select } = useSemesterParam()
  const query = useDeanAnalytics(semesterId)
  const title = t('dean:analytics.title')
  const header = (
    <PageHeader
      title={title}
      actions={<SemesterSelect semesters={semesters} value={selectedId} onChange={select} />}
    />
  )
  if (query.isPending)
    return (
      <div className="flex flex-col gap-6">
        {header}
        <Skeleton className="h-64 w-full" aria-busy="true" />
      </div>
    )
  if (query.isError)
    return (
      <div className="flex flex-col gap-6">
        {header}
        <ErrorState onRetry={() => void query.refetch()} />
      </div>
    )
  const a = query.data
  return (
    <div className="flex flex-col gap-6">
      {header}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          to="/dean/students"
          label={t('dean:analytics.stats.students')}
          value={a.totals.students}
        />
        <StatCard label={t('dean:analytics.stats.avgGpa')} value={formatGpa(a.totals.avgGpa)} />
        <StatCard
          label={t('dean:analytics.stats.attendance')}
          value={formatPercent(a.totals.attendanceRate)}
        />
        <StatCard
          label={t('dean:analytics.stats.atRisk')}
          value={a.totals.atRisk}
          sub={t('dean:analytics.stats.atRiskSub')}
        />
      </div>
      <GroupsCard groups={a.groups} />
      <div className="grid gap-4 lg:grid-cols-2">
        <BarCard
          title={t('dean:analytics.distribution.title')}
          series={t('dean:analytics.distribution.series')}
          data={a.gradeDistribution.map((d) => ({ label: d.letter, value: d.count }))}
          empty={t('dean:analytics.distribution.empty')}
        />
        <BarCard
          title={t('dean:analytics.byType.title')}
          series={t('dean:analytics.byType.series')}
          data={a.achievementsByType.map((d) => ({
            label: t(`enums:achievementType.${d.type}`),
            value: d.count,
          }))}
          empty={t('dean:analytics.byType.empty')}
        />
      </div>
      <TopStudentsCard rows={a.topStudents} />
    </div>
  )
}
