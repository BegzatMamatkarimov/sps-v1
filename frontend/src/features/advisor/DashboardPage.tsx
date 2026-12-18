import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { useAdvisorOverview, useAdvisorStudents } from '@/api/staff'
import type { StaffStudentRow } from '@/api/staff.types'
import { ApiError } from '@/api/client'
import { DataTable, type Column } from '@/components/DataTable'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { GroupReportsMenu } from '@/components/DownloadMenu'
import { PageHeader } from '@/components/PageHeader'
import { RiskBar } from '@/components/RiskBar'
import { StatCard } from '@/components/StatCard'
import { RiskBadge } from '@/components/badges'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatGpa, formatPercent } from '@/lib/format'
import { reasonText } from '@/lib/riskReasons'
import { WaitingCard } from './WaitingCard'

/** `/advisor`: the group at a glance, who needs attention and what waits for a review. */
export function AdvisorDashboardPage() {
  const { t } = useTranslation(['advisor', 'student', 'reports'])
  const overview = useAdvisorOverview()
  const students = useAdvisorStudents()
  const navigate = useNavigate()

  if (overview.isPending) return <Skeleton className="h-64 w-full" aria-busy="true" />
  if (overview.isError) {
    const none = overview.error instanceof ApiError && overview.error.status === 404
    return none ? (
      <EmptyState title={t('advisor:dashboard.noGroup')} />
    ) : (
      <ErrorState onRetry={() => void overview.refetch()} />
    )
  }
  const o = overview.data
  const attention = (students.data ?? [])
    .filter((s) => s.risk.level !== 'LOW')
    .sort((a, b) => b.risk.score - a.risk.score || a.fullName.localeCompare(b.fullName))
  const columns: Column<StaffStudentRow>[] = [
    { key: 'student', header: t('advisor:students.columns.student'), cell: (s) => s.fullName },
    {
      key: 'risk',
      header: t('advisor:students.columns.risk'),
      cell: (s) => (
        <RiskBadge level={s.risk.level} method={s.risk.method} probability={s.risk.probability} />
      ),
    },
    {
      key: 'reasons',
      header: t('advisor:attention.reasons'),
      cell: (s) => s.risk.reasons.map((c) => reasonText(t, c)).join('; '),
    },
  ]
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('advisor:dashboard.title', { group: o.group.name })}
        description={t('advisor:dashboard.course', { course: o.group.course })}
        actions={<GroupReportsMenu groupId={o.group.id} label={t('reports:groupMenu')} />}
      />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          to="/advisor/students"
          label={t('advisor:stats.students')}
          value={o.studentCount}
        />
        <StatCard label={t('advisor:stats.avgGpa')} value={formatGpa(o.avgGpa)} />
        <StatCard label={t('advisor:stats.attendance')} value={formatPercent(o.attendanceRate)} />
        <StatCard
          to="/advisor/reviews"
          label={t('advisor:stats.pending')}
          value={o.pendingReviews}
        />
      </div>
      <Card>
        <CardHeader>
          <h2 className="text-section-title">{t('advisor:riskCard.title')}</h2>
        </CardHeader>
        <CardContent>
          <RiskBar split={o.risk} />
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <h2 className="text-section-title">{t('advisor:attention.title')}</h2>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={students.isSuccess ? attention : undefined}
            getRowId={(s) => s.studentId}
            isLoading={students.isPending}
            isError={students.isError}
            onRetry={() => void students.refetch()}
            empty={{ title: t('advisor:attention.empty') }}
            onRowClick={(s) => navigate(`/advisor/students/${s.studentId}`)}
            hidePagination
            pageSize={Math.max(attention.length, 1)}
          />
        </CardContent>
      </Card>
      <WaitingCard />
    </div>
  )
}
