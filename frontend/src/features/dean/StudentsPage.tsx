import { useTranslation } from 'react-i18next'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import { useDeanGroups, useDeanStudents } from '@/api/dean'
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

const PAGE_SIZE = 20
const RISKS: RiskLevel[] = ['LOW', 'MEDIUM', 'HIGH']
const ALL = 'all'

/** `/dean/students`: the faculty's students. Search, group, risk and page all live in the URL. */
export function DeanStudentsPage() {
  const { t } = useTranslation(['dean', 'enums'])
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const location = useLocation()
  const groupId = params.get('groupId') ?? undefined
  const risk = (RISKS as string[]).includes(params.get('risk') ?? '')
    ? (params.get('risk') as RiskLevel)
    : undefined
  const page = Math.max(1, Number(params.get('page')) || 1)
  const { text, setText, applied } = useUrlSearchText()
  const groups = useDeanGroups()
  const query = useDeanStudents({ q: applied || undefined, groupId, risk, page, limit: PAGE_SIZE })

  /** Changes some parameters; any filter change goes back to the first page. */
  const update = (changes: Record<string, string | undefined>, keepPage = false) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [k, v] of Object.entries(changes)) {
          if (v) next.set(k, v)
          else next.delete(k)
        }
        if (!keepPage) next.delete('page')
        return next
      },
      { replace: true },
    )

  const columns: Column<StaffStudentRow>[] = [
    {
      key: 'student',
      header: t('dean:students.columns.student'),
      cell: (s) => (
        <div>
          <div>{s.fullName}</div>
          <div className="text-caption">{s.studentNumber}</div>
        </div>
      ),
    },
    { key: 'group', header: t('dean:students.columns.group'), cell: (s) => s.groupName },
    {
      key: 'gpa',
      header: t('dean:students.columns.gpa'),
      cell: (s) => formatGpa(s.gpa),
      align: 'right',
    },
    {
      key: 'attendance',
      header: t('dean:students.columns.attendance'),
      cell: (s) => formatPercent(s.attendanceRate),
      align: 'right',
    },
    {
      key: 'risk',
      header: t('dean:students.columns.risk'),
      cell: (s) => (
        <RiskBadge level={s.risk.level} method={s.risk.method} probability={s.risk.probability} />
      ),
    },
    {
      key: 'points',
      header: t('dean:students.columns.points'),
      cell: (s) => s.points,
      align: 'right',
    },
  ]
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('dean:students.title')} />
      <div className="flex flex-wrap items-end gap-3">
        <div className="w-72">
          <TextField
            label={t('dean:students.searchLabel')}
            placeholder={t('dean:students.search')}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        </div>
        <Select
          value={groupId ?? ALL}
          onValueChange={(v) => update({ groupId: v === ALL ? undefined : v })}
        >
          <SelectTrigger aria-label={t('dean:students.groupLabel')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t('dean:students.groupAll')}</SelectItem>
            {(groups.data ?? []).map((g) => (
              <SelectItem key={g.id} value={g.id}>
                {g.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          value={risk ?? ALL}
          onValueChange={(v) => update({ risk: v === ALL ? undefined : v })}
        >
          <SelectTrigger aria-label={t('dean:students.riskLabel')} className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t('dean:students.riskAll')}</SelectItem>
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
        rows={query.data?.items}
        getRowId={(s) => s.studentId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('dean:students.empty'), description: t('dean:students.emptyHint') }}
        pageSize={PAGE_SIZE}
        page={page}
        total={query.data?.total}
        onPageChange={(p) => update({ page: p > 1 ? String(p) : undefined }, true)}
        onRowClick={(s) =>
          navigate(`/dean/students/${s.studentId}`, {
            state: { from: location.pathname + location.search },
          })
        }
      />
    </div>
  )
}
