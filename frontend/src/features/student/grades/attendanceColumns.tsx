import type { TFunction } from 'i18next'
import type { AttendanceRow } from '@/api/student.types'
import type { Column } from '@/components/DataTable'
import { ProgressBar } from '@/components/ProgressBar'
import { DASH, formatPercent } from '@/lib/format'

/** Columns of an attendance table (student page and staff view). */
export function attendanceColumns(t: TFunction): Column<AttendanceRow>[] {
  const column = (key: 'present' | 'late' | 'absent' | 'excused'): Column<AttendanceRow> => ({
    key,
    header: t(`attendance.columns.${key}`),
    cell: (r) => r[key],
    align: 'right',
  })
  return [
    {
      key: 'subject',
      header: t('attendance.columns.subject'),
      cell: (r) => r.subjectName,
      sortValue: (r) => r.subjectName,
    },
    column('present'),
    column('late'),
    column('absent'),
    column('excused'),
    {
      key: 'rate',
      header: t('attendance.columns.rate'),
      align: 'right',
      sortValue: (r) => r.rate,
      cell: (r) =>
        r.rate === undefined ? (
          DASH
        ) : (
          <div className="ml-auto flex w-36 items-center gap-2">
            <ProgressBar value={r.rate} label={`${r.subjectName}: ${formatPercent(r.rate)}`} />
            <span className="w-10 text-right">{formatPercent(r.rate)}</span>
          </div>
        ),
    },
  ]
}
