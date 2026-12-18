import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import type { RatingRow } from '@/api/student.types'
import { DataTable, type Column } from '@/components/DataTable'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { formatGpa } from '@/lib/format'

/** The five best students of the faculty in the mode "GPA + achievements". */
export function TopStudentsCard({ rows }: { rows: RatingRow[] }) {
  const { t } = useTranslation('dean')
  const navigate = useNavigate()
  const columns: Column<RatingRow>[] = [
    { key: 'place', header: t('analytics.top.columns.place'), cell: (r) => r.rank, align: 'right' },
    { key: 'student', header: t('analytics.top.columns.student'), cell: (r) => r.fullName },
    { key: 'group', header: t('analytics.top.columns.group'), cell: (r) => r.groupName },
    {
      key: 'gpa',
      header: t('analytics.top.columns.gpa'),
      cell: (r) => formatGpa(r.gpa),
      align: 'right',
    },
    {
      key: 'points',
      header: t('analytics.top.columns.points'),
      cell: (r) => r.points,
      align: 'right',
    },
    {
      key: 'score',
      header: t('analytics.top.columns.score'),
      cell: (r) => formatGpa(r.score),
      align: 'right',
    },
  ]
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('analytics.top.title')}</h2>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={rows}
          getRowId={(r) => r.studentId}
          empty={{ title: t('analytics.top.empty') }}
          onRowClick={(r) => navigate(`/dean/students/${r.studentId}`)}
          hidePagination
          pageSize={Math.max(rows.length, 1)}
        />
      </CardContent>
    </Card>
  )
}
