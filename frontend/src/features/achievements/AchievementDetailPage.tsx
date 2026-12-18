import { ArrowLeftIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'
import { useAchievement, useDeleteAchievement } from '@/api/achievements'
import { StatusBadge } from '@/components/badges'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { errorText } from '@/lib/errors'
import { DetailsCard, HackathonCard, ProofCard, ReviewCard } from './DetailCards'

/** /student/achievements/:id */
export function AchievementDetailPage() {
  const { t } = useTranslation('achievements', { useSuspense: true })
  const { id } = useParams()
  const navigate = useNavigate()
  const query = useAchievement(id)
  const del = useDeleteAchievement()
  const [confirming, setConfirming] = useState(false)

  function remove() {
    if (!id) return
    del.mutate(id, {
      onSuccess: () => {
        toast.success(t('deleted'))
        navigate('/student/achievements', { replace: true })
      },
      onError: (e) => toast.error(errorText(t, e)),
      onSettled: () => setConfirming(false),
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <Link
        to="/student/achievements"
        className="text-muted-foreground hover:text-foreground inline-flex w-fit items-center gap-1 text-sm"
      >
        <ArrowLeftIcon className="size-4" aria-hidden />
        {t('detail.back')}
      </Link>
      <QueryBoundary query={query} skeleton={<Skeleton className="h-64 w-full" />}>
        {(a) => (
          <>
            <PageHeader
              title={a.title}
              actions={
                <>
                  <StatusBadge status={a.status} />
                  {a.status !== 'APPROVED' && (
                    <>
                      <Button asChild variant="secondary" size="sm">
                        <Link to={`/student/achievements/${a.id}/edit`}>{t('edit')}</Link>
                      </Button>
                      <Button variant="destructive" size="sm" onClick={() => setConfirming(true)}>
                        {t('delete')}
                      </Button>
                    </>
                  )}
                </>
              }
            />
            <div className="grid gap-4 lg:grid-cols-2">
              <DetailsCard a={a} />
              <HackathonCard a={a} />
              <ProofCard a={a} />
              <ReviewCard a={a} />
            </div>
            <ConfirmDialog
              open={confirming}
              onOpenChange={setConfirming}
              title={t('deleteConfirm.title')}
              description={t('deleteConfirm.text', { title: a.title })}
              confirmLabel={t('deleteConfirm.confirm')}
              destructive
              loading={del.isPending}
              onConfirm={remove}
            />
          </>
        )}
      </QueryBoundary>
    </div>
  )
}
