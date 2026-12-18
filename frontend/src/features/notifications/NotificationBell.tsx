import { BellIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'
import { useMarkAllRead, useNotices, useUnreadCount } from '@/api/notifications'
import { errorText } from '@/lib/errors'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Skeleton } from '@/components/ui/skeleton'
import { NoticeRow } from './NoticeRow'

const LAST = 10

/** Topbar bell: unread badge (polled every minute), the last ten notices and "Mark all read". */
export function NotificationBell() {
  const { t } = useTranslation('notifications')
  const [open, setOpen] = useState(false)
  const count = useUnreadCount()
  const unread = count.data ?? 0
  const list = useNotices({ page: 1, limit: LAST })
  const markAll = useMarkAllRead()

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        // the poll only refreshes the count: opening shows the notices that arrived since the last look
        if (next) void list.refetch()
      }}
    >
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          className="relative"
          aria-label={unread > 0 ? t('bellWithCount', { count: unread }) : t('bell')}
        >
          <BellIcon aria-hidden />
          {unread > 0 && (
            <span
              aria-hidden
              className="bg-danger text-primary-foreground absolute -top-0.5 -right-0.5 flex h-4 min-w-4 items-center justify-center rounded-full px-1 text-[10px] leading-none font-semibold tabular-nums"
            >
              {unread > 99 ? '99+' : unread}
            </span>
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent
        align="end"
        aria-label={t('title')}
        className="w-[min(24rem,calc(100vw-2rem))] p-0"
      >
        <div className="flex items-center justify-between gap-2 border-b px-3 py-2">
          <h2 className="text-sm font-semibold">{t('title')}</h2>
          <Button
            variant="ghost"
            size="sm"
            disabled={unread === 0}
            loading={markAll.isPending}
            onClick={() =>
              markAll.mutate(undefined, { onError: (e) => toast.error(errorText(t, e)) })
            }
          >
            {t('markAll')}
          </Button>
        </div>
        <div className="max-h-96 overflow-y-auto p-1">
          {list.isPending ? (
            <Skeleton aria-busy="true" className="m-2 h-16" />
          ) : list.isError ? (
            <p role="alert" className="text-muted-foreground p-3 text-sm">
              {t('loadFailed')}
            </p>
          ) : list.data.items.length === 0 ? (
            <p className="text-muted-foreground p-3 text-sm">{t('empty')}</p>
          ) : (
            <ul>
              {list.data.items.map((n) => (
                <li key={n.id}>
                  <NoticeRow notice={n} onOpen={() => setOpen(false)} />
                </li>
              ))}
            </ul>
          )}
        </div>
        <div className="border-t p-2 text-center">
          <Link
            to="/notifications"
            onClick={() => setOpen(false)}
            className="text-brand text-sm font-medium hover:underline"
          >
            {t('viewAll')}
          </Link>
        </div>
      </PopoverContent>
    </Popover>
  )
}
