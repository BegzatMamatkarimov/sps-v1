import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams } from 'react-router'
import { useAdvisorOverview, useAdvisorRating } from '@/api/staff'
import type { RatingMode, RatingRow } from '@/api/student.types'
import { DataTable } from '@/components/DataTable'
import { PageHeader } from '@/components/PageHeader'
import { SegmentedControl } from '@/components/SegmentedControl'
import { ratingColumns } from '@/features/student/rating/columns'

const MODES: RatingMode[] = ['gpa', 'gpa_plus']

/** `/advisor/rating`: the group ranked like the student sees it, without a "You" row; rows open the student page. */
export function AdvisorRatingPage() {
  const { t } = useTranslation(['advisor', 'student'])
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const mode: RatingMode = (MODES as string[]).includes(params.get('mode') ?? '')
    ? (params.get('mode') as RatingMode)
    : 'gpa'
  const query = useAdvisorRating(mode)
  const overview = useAdvisorOverview()
  const group = overview.data?.group.name

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={group ? t('advisor:rating.title', { group }) : t('advisor:rating.titlePlain')}
        actions={
          <SegmentedControl
            label={t('student:rating.modeLabel')}
            value={mode}
            options={MODES.map((m) => ({ value: m, label: t(`student:rating.modes.${m}`) }))}
            onChange={(m) =>
              setParams(
                (p) => {
                  const next = new URLSearchParams(p)
                  if (m === 'gpa') next.delete('mode')
                  else next.set('mode', m)
                  return next
                },
                { replace: true },
              )
            }
          />
        }
      />
      <DataTable<RatingRow>
        columns={ratingColumns(t, false)}
        rows={query.data}
        getRowId={(r) => r.studentId}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('advisor:students.empty') }}
        onRowClick={(r) => navigate(`/advisor/students/${r.studentId}`)}
      />
    </div>
  )
}
