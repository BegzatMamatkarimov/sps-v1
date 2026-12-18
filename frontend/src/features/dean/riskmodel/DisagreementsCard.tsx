import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import type { Disagreement, RiskCompare } from '@/api/riskModel.types'
import { DataTable, type Column } from '@/components/DataTable'
import { RiskBadge } from '@/components/badges'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

/** Students the two methods rate differently, the widest gap first (the API sorts them). */
export function DisagreementsCard({ compare }: { compare: RiskCompare }) {
  const { t } = useTranslation('dean')
  const navigate = useNavigate()
  const columns: Column<Disagreement>[] = [
    {
      key: 'student',
      header: t('riskModel.disagreements.student'),
      cell: (d) => d.fullName,
      sortValue: (d) => d.fullName,
    },
    {
      key: 'group',
      header: t('riskModel.disagreements.group'),
      cell: (d) => d.groupName,
      sortValue: (d) => d.groupName,
    },
    {
      key: 'rules',
      header: t('riskModel.disagreements.rules'),
      cell: (d) => <RiskBadge level={d.rules.level} />,
    },
    {
      key: 'ml',
      header: t('riskModel.disagreements.ml'),
      cell: (d) => <RiskBadge level={d.ml.level} method="ML" probability={d.ml.probability} />,
    },
  ]
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('riskModel.disagreements.title')}</h2>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={compare.disagreements}
          getRowId={(d) => d.studentId}
          pageSize={10}
          density="compact"
          empty={{ title: t('riskModel.disagreements.empty') }}
          onRowClick={(d) => void navigate(`/dean/students/${d.studentId}`)}
        />
      </CardContent>
    </Card>
  )
}
