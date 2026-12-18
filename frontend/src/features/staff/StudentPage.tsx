import { ArrowLeftIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link, useLocation, useParams, useSearchParams } from 'react-router'
import { useStudentProfile } from '@/api/staff'
import { ApiError } from '@/api/client'
import { StudentReportsMenu } from '@/components/DownloadMenu'
import { ErrorState } from '@/components/ErrorState'
import { StatCard } from '@/components/StatCard'
import { RiskBadge } from '@/components/badges'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { DASH, formatGpa, formatPercent, initials } from '@/lib/format'
import { reasonText } from '@/lib/riskReasons'
import { StudentTabs, type StudentTab } from './StudentTabs'

const TABS: StudentTab[] = ['grades', 'trend', 'attendance', 'achievements']

/** `/advisor/students/:id` and `/dean/students/:id`: one student, read-only. The back link goes to the list of the caller's role. */
export function StaffStudentPage() {
  const { t } = useTranslation(['staff', 'student'])
  const { id } = useParams()
  const { pathname, state } = useLocation()
  const [params, setParams] = useSearchParams()
  const query = useStudentProfile(id)
  const area = pathname.startsWith('/dean') ? '/dean/students' : '/advisor/students'
  // the list the user came from, with its filters and page; a direct visit goes to the bare list
  const from = (state as { from?: string } | null)?.from
  const list = from?.startsWith(area) ? from : area
  const requested = params.get('tab')
  const tab: StudentTab = TABS.find((x) => x === requested) ?? 'grades'

  const back = (
    <Link
      to={list}
      className="text-brand inline-flex min-h-10 items-center gap-1 text-sm hover:underline"
    >
      <ArrowLeftIcon className="size-4" aria-hidden /> {t('staff:back')}
    </Link>
  )
  if (query.isPending) return <Skeleton className="h-64 w-full" aria-busy="true" />
  if (query.isError) {
    const missing = query.error instanceof ApiError && query.error.status === 404
    return (
      <div className="flex flex-col gap-4">
        {back}
        <ErrorState
          message={missing ? t('staff:notFound') : undefined}
          onRetry={missing ? undefined : () => void query.refetch()}
        />
      </div>
    )
  }
  const { user, summary } = query.data
  return (
    <div className="flex flex-col gap-6">
      {back}
      <header className="flex items-center gap-4">
        <Avatar className="size-14">
          <AvatarFallback className="bg-muted">{initials(user.fullName)}</AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1">
          <h1 className="text-page-title">{user.fullName}</h1>
          <p className="text-caption">
            {t('staff:caption', {
              group: user.group?.name ?? DASH,
              number: user.studentNumber ?? DASH,
            })}
          </p>
        </div>
        <RiskBadge
          level={summary.risk.level}
          method={summary.risk.method}
          probability={summary.risk.probability}
        />
        <StudentReportsMenu studentId={user.id} documents={['transcript', 'portfolio']} />
      </header>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label={t('staff:stats.gpa')} value={formatGpa(summary.gpa)} />
        <StatCard
          label={t('staff:stats.attendance')}
          value={formatPercent(summary.attendanceRate)}
        />
        <StatCard
          label={t('staff:stats.rating')}
          value={t('staff:stats.ratingPlace', {
            place: summary.rank.gpa.place,
            of: summary.rank.gpa.of,
          })}
        />
        <StatCard label={t('staff:stats.points')} value={summary.achievements.points} />
      </div>
      {summary.risk.level !== 'LOW' && (
        <Card>
          <CardHeader>
            <h2 className="text-section-title">{t('staff:reasons.title')}</h2>
          </CardHeader>
          <CardContent>
            <ul className="list-disc space-y-1 pl-5">
              {summary.risk.reasons.map((r) => (
                <li key={r}>{reasonText(t, r)}</li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}
      <StudentTabs
        profile={query.data}
        tab={tab}
        onTab={(x) => setParams({ tab: x }, { replace: true })}
      />
    </div>
  )
}
