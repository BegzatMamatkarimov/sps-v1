import { useTranslation } from 'react-i18next'
import type { OfferingStudent } from '@/api/teacher.types'
import { DataTable, type Column } from '@/components/DataTable'
import { RiskBadge } from '@/components/badges'
import { DASH, formatPercent } from '@/lib/format'

/** The read-only list of the offering's students: attendance, total and risk. */
export function StudentsTab({ students }: { students: OfferingStudent[] }) {
  const { t } = useTranslation('teacher')
  const columns: Column<OfferingStudent>[] = [
    {
      key: 'student',
      header: t('columns.student'),
      cell: (s) => s.fullName,
      sortValue: (s) => s.fullName,
    },
    {
      key: 'attendance',
      header: t('columns.attendance'),
      cell: (s) => formatPercent(s.attendanceRate),
      sortValue: (s) => s.attendanceRate ?? -1,
      align: 'right',
    },
    {
      key: 'total',
      header: t('columns.total'),
      cell: (s) => s.total ?? DASH,
      sortValue: (s) => s.total ?? -1,
      align: 'right',
    },
    {
      key: 'risk',
      header: t('columns.risk'),
      cell: (s) => (
        <RiskBadge level={s.risk.level} method={s.risk.method} probability={s.risk.probability} />
      ),
    },
  ]
  return (
    <DataTable
      columns={columns}
      rows={students}
      getRowId={(s) => s.studentId}
      empty={{ title: t('empty.students') }}
      hidePagination
      pageSize={students.length || 1}
    />
  )
}
