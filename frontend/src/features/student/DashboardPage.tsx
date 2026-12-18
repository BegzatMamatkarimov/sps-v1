import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/auth'
import { useSemesters, useStudentSummary } from '@/api/student'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Skeleton } from '@/components/ui/skeleton'
import { CurrentGradesCard } from './dashboard/CurrentGradesCard'
import { GpaTrendCard } from './dashboard/GpaTrendCard'
import { RecentAchievementsCard } from './dashboard/RecentAchievementsCard'
import { UpcomingEventsCard } from './dashboard/UpcomingEventsCard'
import { RiskBanner } from './dashboard/RiskBanner'
import { StatGrid } from './dashboard/StatGrid'

function StatsSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {[0, 1, 2, 3].map((i) => (
        <Skeleton key={i} className="h-28" />
      ))}
    </div>
  )
}

export function DashboardPage() {
  const { t } = useTranslation('student', { useSuspense: true })
  const { data: user } = useMe()
  const summary = useStudentSummary()
  const { data: semesters } = useSemesters()
  const current = semesters?.find((s) => s.isCurrent)
  const firstName = user?.fullName.split(/\s+/)[0] ?? ''
  const group = user?.group?.name ?? ''

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title={t('dashboard.greeting', { name: firstName })}
        description={
          current
            ? t('dashboard.caption', { group, semester: current.name })
            : t('dashboard.captionNoSemester', { group })
        }
      />
      <QueryBoundary query={summary} skeleton={<StatsSkeleton />}>
        {(s) => (
          <div className="flex flex-col gap-4">
            <RiskBanner risk={s.risk} />
            <StatGrid summary={s} />
          </div>
        )}
      </QueryBoundary>
      <div className="grid gap-4 lg:grid-cols-2">
        <GpaTrendCard />
        <CurrentGradesCard />
        <UpcomingEventsCard />
        <RecentAchievementsCard />
      </div>
    </div>
  )
}
