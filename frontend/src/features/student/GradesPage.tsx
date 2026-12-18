import { useTranslation } from 'react-i18next'
import { gradeColumns } from './grades/gradeColumns'
import { useDebtSubjects } from '@/api/debts'
import { useStudentGrades } from '@/api/student'
import type { GradeRow } from '@/api/student.types'
import { DataTable } from '@/components/DataTable'
import { StudentReportsMenu } from '@/components/DownloadMenu'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { StatCard } from '@/components/StatCard'
import { formatGpa } from '@/lib/format'
import { SemesterSelect } from '@/components/SemesterSelect'
import { useSemesterParam } from '@/lib/useSemesterParam'

export function GradesPage() {
  const { t } = useTranslation('student', { useSuspense: true })
  const { semesters, selectedId, semesterId, select } = useSemesterParam()
  const query = useStudentGrades(semesterId)
  const items = query.data?.items
  const debts = useDebtSubjects()

  const columns = gradeColumns(t, debts)
  const credits = (items ?? []).reduce((sum, r) => sum + r.subject.credits, 0)
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('grades.title')}
        actions={
          <>
            <SemesterSelect semesters={semesters} value={selectedId} onChange={select} />
            <StudentReportsMenu documents={['transcript']} />
          </>
        }
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <StatCard
          label={t('grades.semesterGpa')}
          value={
            query.isPending ? <Skeleton className="h-9 w-16" /> : formatGpa(query.data?.semesterGpa)
          }
        />
        <StatCard
          label={t('grades.credits')}
          value={query.isPending ? <Skeleton className="h-9 w-16" /> : credits}
        />
      </div>
      <DataTable
        columns={columns}
        rows={sortedBySubject(items)}
        getRowId={(r) => r.offeringId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('grades.empty') }}
        pageSize={50}
      />
    </div>
  )
}

function sortedBySubject(items: GradeRow[] | undefined): GradeRow[] | undefined {
  return items && [...items].sort((a, b) => a.subject.name.localeCompare(b.subject.name))
}
