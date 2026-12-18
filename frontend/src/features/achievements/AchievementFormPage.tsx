import { useTranslation } from 'react-i18next'
import { Navigate, useParams, useSearchParams } from 'react-router'
import { useAchievement } from '@/api/achievements'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Skeleton } from '@/components/ui/skeleton'
import { AchievementForm } from './AchievementForm'

/** /student/achievements/new and /student/achievements/:id/edit */
export function AchievementFormPage() {
  const { t } = useTranslation('achievements', { useSuspense: true })
  const { id } = useParams()
  const [params] = useSearchParams()
  const query = useAchievement(id)
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={id ? t('form.titleEdit') : t('form.titleNew')} />
      {id ? (
        <QueryBoundary query={query} skeleton={<Skeleton className="mx-auto h-96 max-w-[640px]" />}>
          {(a) =>
            a.status === 'APPROVED' ? (
              <Navigate to={`/student/achievements/${a.id}`} replace />
            ) : (
              <AchievementForm achievement={a} />
            )
          }
        </QueryBoundary>
      ) : (
        <AchievementForm prefillEventId={params.get('eventId') ?? undefined} />
      )}
    </div>
  )
}
