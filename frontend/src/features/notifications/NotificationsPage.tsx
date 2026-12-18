import { BellIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMarkAllRead, useNotices, useUnreadCount } from '@/api/notifications'
import { DataTablePagination } from '@/components/DataTablePagination'
import { EmptyState } from '@/components/EmptyState'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { toast } from 'sonner'
import { errorText } from '@/lib/errors'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { NoticeRow } from './NoticeRow'

const PAGE_SIZE = 20

/** `/notifications`: every notice of the user, newest first, with paging. */
export function NotificationsPage() {
  const { t } = useTranslation('notifications')
  const [page, setPage] = useState(1)
  const query = useNotices({ page, limit: PAGE_SIZE })
  const unread = useUnreadCount().data ?? 0
  const markAll = useMarkAllRead()

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t('title')}
        actions={
          <Button
            variant="secondary"
            disabled={unread === 0}
            loading={markAll.isPending}
            onClick={() =>
              markAll.mutate(undefined, { onError: (e) => toast.error(errorText(t, e)) })
            }
          >
            {t('markAll')}
          </Button>
        }
      />
      <QueryBoundary
        query={query}
        skeleton={<Skeleton className="h-64 w-full" />}
        isEmpty={(d) => d.total === 0}
        empty={<EmptyState icon={<BellIcon />} title={t('empty')} description={t('emptyHint')} />}
      >
        {(data) => (
          <div className="bg-surface rounded-lg border p-1">
            <ul>
              {data.items.map((n) => (
                <li key={n.id}>
                  <NoticeRow notice={n} />
                </li>
              ))}
            </ul>
            <DataTablePagination
              page={page}
              pageSize={PAGE_SIZE}
              total={data.total}
              onPageChange={setPage}
            />
          </div>
        )}
      </QueryBoundary>
    </div>
  )
}
