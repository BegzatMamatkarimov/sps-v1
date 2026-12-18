import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { errorText } from '@/lib/errors'
import { useNavigate } from 'react-router'
import { useMarkRead } from '@/api/notifications'
import type { Notice } from '@/api/notifications.types'
import { useMe } from '@/api/auth'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import { describeNotice } from './describe'

/** One notice: opens its target and marks itself read. Unread ones carry a dot and a heavier text. */
export function NoticeRow({ notice, onOpen }: { notice: Notice; onOpen?: () => void }) {
  const { t } = useTranslation('notifications')
  const role = useMe().data?.role
  const navigate = useNavigate()
  const markRead = useMarkRead()
  const { text, to } = describeNotice(t, notice, role)
  const unread = notice.readAt === null

  const open = () => {
    if (unread) markRead.mutate(notice.id, { onError: (e) => toast.error(errorText(t, e)) })
    onOpen?.()
    if (to) void navigate(to)
  }
  return (
    <button
      type="button"
      onClick={open}
      className={cn(
        'hover:bg-muted focus-visible:ring-ring flex w-full items-start gap-3 rounded-md p-3 text-left outline-none focus-visible:ring-2',
        unread && 'bg-brand/5',
      )}
    >
      <span
        aria-hidden
        className={cn(
          'mt-1.5 size-2 shrink-0 rounded-full',
          unread ? 'bg-brand' : 'bg-transparent',
        )}
      />
      <span className="min-w-0">
        <span className={cn('block text-sm break-words', unread && 'font-semibold')}>{text}</span>
        <span className="text-caption">{formatDateTime(notice.createdAt)}</span>
        {unread && <span className="sr-only"> · {t('unread')}</span>}
      </span>
    </button>
  )
}
