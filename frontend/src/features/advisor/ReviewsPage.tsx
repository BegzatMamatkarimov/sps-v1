import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { useReviews } from '@/api/advisor'
import type { Achievement } from '@/api/achievements.types'
import type { AchievementStatus } from '@/api/common'
import { DataTable, type Column } from '@/components/DataTable'
import { PageHeader } from '@/components/PageHeader'
import { SegmentedControl } from '@/components/SegmentedControl'
import { LevelBadge } from '@/components/badges'
import { DASH, formatDate } from '@/lib/format'
import { ReviewDialog } from './ReviewDialog'

const TABS: AchievementStatus[] = ['PENDING', 'APPROVED', 'REJECTED']

export function ReviewsPage() {
  const { t } = useTranslation('advisor', { useSuspense: true })
  const [params, setParams] = useSearchParams()
  const tab: AchievementStatus = (TABS as string[]).includes(params.get('status') ?? '')
    ? (params.get('status') as AchievementStatus)
    : 'PENDING'
  const query = useReviews(tab)
  const pendingCount = useReviews('PENDING').data?.total
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const selected = query.data?.items.find((a) => a.id === selectedId)

  const columns: Column<Achievement>[] = [
    {
      key: 'student',
      header: t('reviews.columns.student'),
      cell: (a) => a.studentName ?? DASH,
      sortValue: (a) => a.studentName,
    },
    {
      key: 'title',
      header: t('reviews.columns.title'),
      cell: (a) => a.title,
      sortValue: (a) => a.title,
    },
    {
      key: 'type',
      header: t('reviews.columns.type'),
      cell: (a) => t(`enums:achievementType.${a.type}`),
      sortValue: (a) => a.type,
    },
    {
      key: 'level',
      header: t('reviews.columns.level'),
      cell: (a) => <LevelBadge level={a.level} />,
    },
    {
      key: 'date',
      header: t('reviews.columns.date'),
      cell: (a) => formatDate(a.date),
      sortValue: (a) => a.date,
    },
    {
      key: 'submitted',
      header: t('reviews.columns.submitted'),
      cell: (a) => formatDate(a.createdAt),
      sortValue: (a) => a.createdAt,
    },
  ]

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('reviews.title')}
        actions={
          <SegmentedControl<AchievementStatus>
            label={t('reviews.tabsLabel')}
            value={tab}
            onChange={(v) => setParams(v === 'PENDING' ? {} : { status: v }, { replace: true })}
            options={TABS.map((s) => ({
              value: s,
              label:
                s === 'PENDING' && pendingCount !== undefined
                  ? `${t(`reviews.tabs.${s}`)} ${pendingCount}`
                  : t(`reviews.tabs.${s}`),
            }))}
          />
        }
      />
      <DataTable
        columns={columns}
        rows={query.data?.items}
        getRowId={(a) => a.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: tab === 'PENDING' ? t('reviews.emptyPending') : t('reviews.emptyOther') }}
        onRowClick={(a) => setSelectedId(a.id)}
      />
      {selected && (
        <ReviewDialog
          achievement={selected}
          points={query.data?.points}
          onClose={() => setSelectedId(null)}
        />
      )}
    </div>
  )
}
