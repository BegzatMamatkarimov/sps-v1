import { useTranslation } from 'react-i18next'
import type { AtRiskStudent } from '@/api/teacher.types'
import { DataTable, type Column } from '@/components/DataTable'
import { RiskBadge } from '@/components/badges'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { reasonText } from '@/lib/riskReasons'

const MAX_ROWS = 10

interface Props {
  rows: AtRiskStudent[] | undefined
  isLoading: boolean
  isError: boolean
  onRetry: () => void
}

/** The ten students of the teacher's offerings with the highest risk. */
export function AtRiskCard({ rows, isLoading, isError, onRetry }: Props) {
  const { t } = useTranslation(['teacher', 'student'])
  const columns: Column<AtRiskStudent>[] = [
    { key: 'student', header: t('teacher:columns.student'), cell: (r) => r.fullName },
    { key: 'group', header: t('teacher:columns.group'), cell: (r) => r.groupName },
    {
      key: 'risk',
      header: t('teacher:columns.risk'),
      cell: (r) => (
        <RiskBadge level={r.risk.level} method={r.risk.method} probability={r.risk.probability} />
      ),
    },
    {
      key: 'reasons',
      header: t('teacher:columns.reasons'),
      cell: (r) => r.risk.reasons.map((c) => reasonText(t, c)).join('; '),
    },
  ]
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('teacher:dashboard.atRisk')}</h2>
      </CardHeader>
      <CardContent>
        <DataTable
          columns={columns}
          rows={
            rows &&
            [...rows]
              .sort((a, b) => b.risk.score - a.risk.score || a.fullName.localeCompare(b.fullName))
              .slice(0, MAX_ROWS)
          }
          getRowId={(r) => r.studentId}
          isLoading={isLoading}
          isError={isError}
          onRetry={onRetry}
          empty={{ title: t('teacher:dashboard.noRisk') }}
          hidePagination
          pageSize={MAX_ROWS}
        />
      </CardContent>
    </Card>
  )
}
