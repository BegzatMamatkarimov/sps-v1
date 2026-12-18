import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { useAchievements, useDeleteAchievement } from '@/api/achievements'
import type { Achievement } from '@/api/achievements.types'
import { ACHIEVEMENT_TYPES, type AchievementStatus, type AchievementType } from '@/api/common'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { StudentReportsMenu } from '@/components/DownloadMenu'
import { EmptyState } from '@/components/EmptyState'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { SegmentedControl } from '@/components/SegmentedControl'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { errorText } from '@/lib/errors'
import { AchievementCard } from './AchievementCard'

const STATUSES: AchievementStatus[] = ['PENDING', 'APPROVED', 'REJECTED']
const TYPES = ACHIEVEMENT_TYPES
type Tab = 'ALL' | AchievementStatus

export function AchievementsPage() {
  const { t } = useTranslation('achievements', { useSuspense: true })
  const [params, setParams] = useSearchParams()
  const query = useAchievements()
  const del = useDeleteAchievement()
  const [toDelete, setToDelete] = useState<Achievement | null>(null)

  // status tab and type filter live in the URL; unknown values fall back to "all"
  const tab: Tab = (STATUSES as string[]).includes(params.get('status') ?? '')
    ? (params.get('status') as Tab)
    : 'ALL'
  const type = (TYPES as string[]).includes(params.get('type') ?? '')
    ? (params.get('type') as AchievementType)
    : undefined

  function setParam(key: string, value: string | undefined) {
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (value) next.set(key, value)
        else next.delete(key)
        return next
      },
      { replace: true },
    )
  }

  function confirmDelete() {
    if (!toDelete) return
    del.mutate(toDelete.id, {
      onSuccess: () => toast.success(t('deleted')),
      onError: (e) => toast.error(errorText(t, e)),
      onSettled: () => setToDelete(null),
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('title')}
        actions={
          <>
            <StudentReportsMenu documents={['portfolio']} />
            <Button asChild>
              <Link to="/student/achievements/new">{t('add')}</Link>
            </Button>
          </>
        }
      />
      <QueryBoundary query={query} skeleton={<Skeleton className="h-48 w-full" />}>
        {(all) => {
          const ofType = type ? all.filter((a) => a.type === type) : all
          const count = (s: Tab) =>
            s === 'ALL' ? ofType.length : ofType.filter((a) => a.status === s).length
          const shown = tab === 'ALL' ? ofType : ofType.filter((a) => a.status === tab)
          const points = all
            .filter((a) => a.status === 'APPROVED')
            .reduce((sum, a) => sum + a.points, 0)
          return (
            <>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <SegmentedControl<Tab>
                  label={t('statusTabsLabel')}
                  value={tab}
                  onChange={(v) => setParam('status', v === 'ALL' ? undefined : v)}
                  options={(['ALL', ...STATUSES] as Tab[]).map((s) => ({
                    value: s,
                    label: `${t(`tabs.${s}`)} ${count(s)}`,
                  }))}
                />
                <Select
                  value={type ?? 'ALL'}
                  onValueChange={(v) => setParam('type', v === 'ALL' ? undefined : v)}
                >
                  <SelectTrigger aria-label={t('typeFilter')} className="w-48">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="ALL">{t('allTypes')}</SelectItem>
                    {TYPES.map((x) => (
                      <SelectItem key={x} value={x}>
                        {t(`enums:achievementType.${x}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="shadow-elevation-1 rounded-lg border bg-surface p-4">
                <span className="text-caption">{t('summary')}</span>
                <span className="text-stat ml-3 align-middle">{points}</span>
              </div>
              {all.length === 0 ? (
                <EmptyState
                  title={t('empty.title')}
                  description={t('empty.text')}
                  action={
                    <Button asChild>
                      <Link to="/student/achievements/new">{t('add')}</Link>
                    </Button>
                  }
                />
              ) : shown.length === 0 ? (
                <EmptyState
                  title={t('emptyFiltered.title')}
                  description={t('emptyFiltered.text')}
                />
              ) : (
                <ul className="flex flex-col gap-3">
                  {shown.map((a) => (
                    <li key={a.id}>
                      <AchievementCard achievement={a} onDelete={setToDelete} />
                    </li>
                  ))}
                </ul>
              )}
            </>
          )
        }}
      </QueryBoundary>
      <ConfirmDialog
        open={toDelete !== null}
        onOpenChange={(open) => !open && setToDelete(null)}
        title={t('deleteConfirm.title')}
        description={toDelete ? t('deleteConfirm.text', { title: toDelete.title }) : undefined}
        confirmLabel={t('deleteConfirm.confirm')}
        destructive
        loading={del.isPending}
        onConfirm={confirmDelete}
      />
    </div>
  )
}
