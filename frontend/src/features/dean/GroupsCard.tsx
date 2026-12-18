import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import type { DeanGroupRow } from '@/api/staff.types'
import { DataTable, type Column } from '@/components/DataTable'
import { GroupReportsMenu } from '@/components/DownloadMenu'
import { RiskBar } from '@/components/RiskBar'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { formatGpa, formatPercent } from '@/lib/format'

/** Every group with its numbers and a mini risk bar; a row opens the students list of the group. */
export function GroupsCard({ groups }: { groups: DeanGroupRow[] }) {
  const { t } = useTranslation(['dean', 'reports'])
  const navigate = useNavigate()
  const columns: Column<DeanGroupRow>[] = [
    {
      key: 'group',
      header: t('analytics.groups.columns.group'),
      cell: (g) => g.name,
      sortValue: (g) => g.name,
    },
    {
      key: 'course',
      header: t('analytics.groups.columns.course'),
      cell: (g) => g.course,
      sortValue: (g) => g.course,
      align: 'right',
    },
    {
      key: 'students',
      header: t('analytics.groups.columns.students'),
      cell: (g) => g.students,
      sortValue: (g) => g.students,
      align: 'right',
    },
    {
      key: 'gpa',
      header: t('analytics.groups.columns.avgGpa'),
      cell: (g) => formatGpa(g.avgGpa),
      sortValue: (g) => g.avgGpa ?? -1,
      align: 'right',
    },
    {
      key: 'attendance',
      header: t('analytics.groups.columns.attendance'),
      cell: (g) => formatPercent(g.attendanceRate),
      sortValue: (g) => g.attendanceRate ?? -1,
      align: 'right',
    },
    {
      key: 'risk',
      header: t('analytics.groups.columns.risk'),
      cell: (g) => <RiskBar split={g.risk} compact />,
    },
    {
      key: 'report',
      header: t('analytics.groups.columns.report'),
      cell: (g) => <GroupReportsMenu groupId={g.id} name={g.name} label={t('reports:groupMenu')} />,
    },
    {
      key: 'points',
      header: t('analytics.groups.columns.points'),
      cell: (g) => g.points,
      sortValue: (g) => g.points,
      align: 'right',
    },
  ]
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('analytics.groups.title')}</h2>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={groups}
          getRowId={(g) => g.id}
          empty={{ title: t('analytics.groups.empty') }}
          onRowClick={(g) => navigate(`/dean/students?groupId=${g.id}`)}
          hidePagination
          pageSize={Math.max(groups.length, 1)}
        />
      </CardContent>
    </Card>
  )
}
