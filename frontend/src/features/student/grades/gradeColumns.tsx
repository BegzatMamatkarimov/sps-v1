import type { TFunction } from 'i18next'
import type { GradeRow } from '@/api/student.types'
import type { Column } from '@/components/DataTable'
import { DASH, formatGpa, formatScore } from '@/lib/format'
import { cn } from '@/lib/utils'

/** Columns of a grades table (student page and staff view); `debts` are subject names shown in danger colour. */
export function gradeColumns(t: TFunction, debts: Set<string>): Column<GradeRow>[] {
  return [
    {
      key: 'subject',
      header: t('grades.columns.subject'),
      sortValue: (r) => r.subject.name,
      cell: (r) => (
        <div>
          <div className="font-medium">{r.subject.name}</div>
          <div className="text-caption">{r.subject.code}</div>
        </div>
      ),
    },
    {
      key: 'credits',
      header: t('grades.columns.credits'),
      cell: (r) => r.subject.credits,
      align: 'right',
    },
    { key: 'teacher', header: t('grades.columns.teacher'), cell: (r) => r.teacherName },
    {
      key: 'rk1',
      header: t('grades.columns.rk1'),
      cell: (r) => formatScore(r.rk1),
      align: 'right',
    },
    {
      key: 'rk2',
      header: t('grades.columns.rk2'),
      cell: (r) => formatScore(r.rk2),
      align: 'right',
    },
    {
      key: 'exam',
      header: t('grades.columns.exam'),
      cell: (r) => formatScore(r.exam),
      align: 'right',
    },
    {
      key: 'total',
      header: t('grades.columns.total'),
      cell: (r) => (
        <span className={cn('font-medium', debts.has(r.subject.name) && 'text-danger')}>
          {formatScore(r.total)}
        </span>
      ),
      align: 'right',
    },
    {
      key: 'letter',
      header: t('grades.columns.letter'),
      cell: (r) => r.letter ?? DASH,
      align: 'right',
    },
    {
      key: 'points',
      header: t('grades.columns.points'),
      cell: (r) => formatGpa(r.points),
      align: 'right',
    },
  ]
}
