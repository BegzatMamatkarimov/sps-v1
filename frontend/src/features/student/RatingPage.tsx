import { useSearchParams } from 'react-router'
import { useTranslation } from 'react-i18next'
import { useStudentRating } from '@/api/student'
import type { RatingMode, RatingScope } from '@/api/student.types'
import { DataTable } from '@/components/DataTable'
import { PageHeader } from '@/components/PageHeader'
import { SegmentedControl } from '@/components/SegmentedControl'
import { MyPositionCard } from './rating/MyPositionCard'
import { ratingColumns } from './rating/columns'

const MODES: RatingMode[] = ['gpa', 'gpa_plus']
const SCOPES: RatingScope[] = ['group', 'course']

export function RatingPage() {
  const { t } = useTranslation('student', { useSuspense: true })
  const [params, setParams] = useSearchParams()
  // mode and scope live in the URL; anything unknown falls back to the defaults
  const mode = (MODES as string[]).includes(params.get('mode') ?? '')
    ? (params.get('mode') as RatingMode)
    : 'gpa'
  const scope = (SCOPES as string[]).includes(params.get('scope') ?? '')
    ? (params.get('scope') as RatingScope)
    : 'group'
  const query = useStudentRating(mode, scope)

  function set(key: 'mode' | 'scope', value: string, fallback: string) {
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (value === fallback) next.delete(key)
        else next.set(key, value)
        return next
      },
      { replace: true },
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('rating.title')}
        actions={
          <div className="flex flex-wrap gap-2">
            <SegmentedControl
              label={t('rating.modeLabel')}
              value={mode}
              onChange={(v) => set('mode', v, 'gpa')}
              options={MODES.map((m) => ({ value: m, label: t(`rating.modes.${m}`) }))}
            />
            <SegmentedControl
              label={t('rating.scopeLabel')}
              value={scope}
              onChange={(v) => set('scope', v, 'group')}
              options={SCOPES.map((s) => ({ value: s, label: t(`rating.scopes.${s}`) }))}
            />
          </div>
        }
      />
      {query.data && <MyPositionCard data={query.data} />}
      <DataTable
        columns={ratingColumns(t, scope === 'course')}
        rows={query.data?.items}
        getRowId={(r) => r.studentId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('rating.empty') }}
        rowClassName={(r) => (r.isMe ? 'bg-muted' : undefined)}
        pageSize={50}
      />
      <p className="text-caption">{t(`rating.formula.${mode}`)}</p>
    </div>
  )
}
