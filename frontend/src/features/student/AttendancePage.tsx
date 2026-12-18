import { useTranslation } from 'react-i18next'
import { attendanceColumns } from './grades/attendanceColumns'
import { useStudentAttendance, useStudentSummary } from '@/api/student'
import { DataTable } from '@/components/DataTable'
import { PageHeader } from '@/components/PageHeader'
import { ProgressBar } from '@/components/ProgressBar'
import { StatCard } from '@/components/StatCard'
import { Skeleton } from '@/components/ui/skeleton'
import { formatPercent } from '@/lib/format'
import { SemesterSelect } from '@/components/SemesterSelect'
import { useSemesterParam } from '@/lib/useSemesterParam'

/** Warning and danger colors come from the risk reasons of the API (no thresholds in the browser). */
function toneFor(reasons: string[] | undefined) {
  if (reasons?.includes('LOW_ATTENDANCE')) return 'danger' as const
  if (reasons?.includes('ATTENDANCE_WARNING')) return 'warning' as const
  return 'brand' as const
}

export function AttendancePage() {
  const { t } = useTranslation('student', { useSuspense: true })
  const { semesters, selectedId, semesterId, select } = useSemesterParam()
  const query = useStudentAttendance(semesterId)
  const summary = useStudentSummary()
  const rate = query.data?.rate
  // the risk reasons describe the current semester, so the colour applies only to it
  const viewingCurrent =
    semesterId === undefined || semesters.find((s) => s.id === semesterId)?.isCurrent
  const tone = viewingCurrent ? toneFor(summary.data?.risk.reasons) : 'brand'

  const columns = attendanceColumns(t)
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('attendance.title')}
        actions={<SemesterSelect semesters={semesters} value={selectedId} onChange={select} />}
      />
      <StatCard
        className="max-w-sm"
        label={t('attendance.overall')}
        value={query.isPending ? <Skeleton className="h-9 w-16" /> : formatPercent(rate)}
        sub={
          rate !== undefined && (
            <ProgressBar
              className="mt-1"
              tone={tone}
              value={rate}
              label={t('attendance.overall')}
            />
          )
        }
      />
      <DataTable
        columns={columns}
        rows={query.data?.items}
        getRowId={(r) => r.offeringId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('attendance.empty') }}
        pageSize={50}
      />
    </div>
  )
}
