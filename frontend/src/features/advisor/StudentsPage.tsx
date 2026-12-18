import { useTranslation } from 'react-i18next'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import { useAdvisorStudents } from '@/api/staff'
import type { RiskLevel } from '@/api/common'
import type { StaffStudentRow } from '@/api/staff.types'
import { DataTable, type Column } from '@/components/DataTable'
import { PageHeader } from '@/components/PageHeader'
import { TextField } from '@/components/TextField'
import { RiskBadge } from '@/components/badges'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { formatGpa, formatPercent } from '@/lib/format'
import { useUrlSearchText } from '@/lib/useUrlSearchText'

const RISKS: RiskLevel[] = ['LOW', 'MEDIUM', 'HIGH']
const ALL = 'all'

/** `/advisor/students`: the group with a search and a risk filter; both live in the URL. */
export function AdvisorStudentsPage() {
  const { t } = useTranslation(['advisor', 'enums'])
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const location = useLocation()
  const risk = (RISKS as string[]).includes(params.get('risk') ?? '')
    ? (params.get('risk') as RiskLevel)
    : undefined
  const { text, setText, applied } = useUrlSearchText()
  const query = useAdvisorStudents({ q: applied || undefined, risk })

  const columns: Column<StaffStudentRow>[] = [
    {
      key: 'student',
      header: t('advisor:students.columns.student'),
      cell: (s) => (
        <div>
          <div>{s.fullName}</div>
          <div className="text-caption">{s.studentNumber}</div>
        </div>
      ),
      sortValue: (s) => s.fullName,
    },
    {
      key: 'gpa',
      header: t('advisor:students.columns.gpa'),
      cell: (s) => formatGpa(s.gpa),
      sortValue: (s) => s.gpa ?? -1,
      align: 'right',
    },
    {
      key: 'attendance',
      header: t('advisor:students.columns.attendance'),
      cell: (s) => formatPercent(s.attendanceRate),
      sortValue: (s) => s.attendanceRate ?? -1,
      align: 'right',
    },
    {
      key: 'risk',
      header: t('advisor:students.columns.risk'),
      cell: (s) => (
        <RiskBadge level={s.risk.level} method={s.risk.method} probability={s.risk.probability} />
      ),
    },
    {
      key: 'points',
      header: t('advisor:students.columns.points'),
      cell: (s) => s.points,
      sortValue: (s) => s.points,
      align: 'right',
    },
  ]
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('advisor:students.title')} />
      <div className="flex flex-wrap items-end gap-3">
        <div className="w-72">
          <TextField
            label={t('advisor:students.searchLabel')}
            placeholder={t('advisor:students.search')}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        </div>
        <Select
          value={risk ?? ALL}
          onValueChange={(v) =>
            setParams(
              (p) => {
                const next = new URLSearchParams(p)
                if (v === ALL) next.delete('risk')
                else next.set('risk', v)
                return next
              },
              { replace: true },
            )
          }
        >
          <SelectTrigger aria-label={t('advisor:students.riskLabel')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t('advisor:students.riskAll')}</SelectItem>
            {RISKS.map((r) => (
              <SelectItem key={r} value={r}>
                {t(`enums:risk.${r}`)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(s) => s.studentId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('advisor:students.empty'), description: t('advisor:students.emptyHint') }}
        onRowClick={(s) =>
          navigate(`/advisor/students/${s.studentId}`, {
            state: { from: location.pathname + location.search },
          })
        }
      />
    </div>
  )
}
