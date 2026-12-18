import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { useDebtSubjects } from '@/api/debts'
import { useStudentGrades } from '@/api/student'
import type { GradeRow } from '@/api/student.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { DASH, formatScore } from '@/lib/format'
import { cn } from '@/lib/utils'

/** Compact table of the current semester with a link to all grades. */
export function CurrentGradesCard() {
  const { t } = useTranslation('student')
  const query = useStudentGrades()
  const debts = useDebtSubjects()
  const columns: Column<GradeRow>[] = [
    { key: 'subject', header: t('table.subject'), cell: (r) => r.subject.name },
    { key: 'rk1', header: t('table.rk1'), cell: (r) => formatScore(r.rk1), align: 'right' },
    { key: 'rk2', header: t('table.rk2'), cell: (r) => formatScore(r.rk2), align: 'right' },
    { key: 'exam', header: t('table.exam'), cell: (r) => formatScore(r.exam), align: 'right' },
    {
      key: 'total',
      header: t('table.total'),
      cell: (r) => (
        <span className={cn(debts.has(r.subject.name) && 'text-danger')}>
          {formatScore(r.total)}
        </span>
      ),
      align: 'right',
    },
    { key: 'letter', header: t('table.letter'), cell: (r) => r.letter ?? DASH, align: 'right' },
  ]
  return (
    <Card className="lg:col-span-2">
      <CardHeader className="flex-row items-center justify-between">
        <h2 className="text-section-title">{t('currentGrades.title')}</h2>
        <Link
          to="/student/grades"
          className="text-brand inline-flex min-h-10 items-center text-sm hover:underline"
        >
          {t('currentGrades.all')}
        </Link>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={query.data?.items}
          getRowId={(r) => r.offeringId}
          isLoading={query.isPending}
          isError={query.isError}
          onRetry={() => void query.refetch()}
          empty={{ title: t('currentGrades.empty') }}
          hidePagination
        />
      </CardContent>
    </Card>
  )
}
