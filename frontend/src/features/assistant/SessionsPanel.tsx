import { MessageSquarePlusIcon, MoreVerticalIcon, Trash2Icon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ChatSession } from '@/api/ai.types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatRelativeDate } from '@/lib/format'
import { cn } from '@/lib/utils'

interface Props {
  sessions: ChatSession[]
  activeId: string | undefined
  onSelect: (id: string) => void
  onNew: () => void
  onDelete: (id: string) => void
  deleting: boolean
}

/** The list of chats: new chat button, one row per chat (title, relative date) with a delete action. */
export function SessionsPanel({ sessions, activeId, onSelect, onNew, onDelete, deleting }: Props) {
  const { t } = useTranslation('assistant')
  const [toDelete, setToDelete] = useState<ChatSession | null>(null)
  return (
    <div className="flex h-full flex-col gap-3 p-3">
      <Button type="button" variant="secondary" icon={<MessageSquarePlusIcon />} onClick={onNew}>
        {t('newChat')}
      </Button>
      {sessions.length === 0 ? (
        <EmptyState title={t('sessions.empty')} />
      ) : (
        <ul aria-label={t('sessions.title')} className="flex flex-col gap-1 overflow-y-auto">
          {sessions.map((s) => (
            <li
              key={s.id}
              className={cn(
                'group flex items-center rounded-md',
                s.id === activeId ? 'bg-muted' : 'hover:bg-muted/60',
              )}
            >
              <button
                type="button"
                aria-current={s.id === activeId ? 'true' : undefined}
                className="min-w-0 flex-1 px-3 py-2 text-left"
                onClick={() => onSelect(s.id)}
              >
                <span className="block truncate text-sm font-medium">
                  {s.title || t('sessions.untitled')}
                </span>
                <span className="text-caption">{formatRelativeDate(s.updatedAt)}</span>
              </button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label={`${t('sessions.menu')}: ${s.title || t('sessions.untitled')}`}
                  >
                    <MoreVerticalIcon aria-hidden />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem variant="destructive" onSelect={() => setToDelete(s)}>
                    <Trash2Icon aria-hidden /> {t('sessions.delete')}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </li>
          ))}
        </ul>
      )}
      <ConfirmDialog
        open={!!toDelete}
        onOpenChange={(open) => !open && setToDelete(null)}
        title={t('sessions.deleteTitle')}
        description={t('sessions.deleteDescription')}
        confirmLabel={t('sessions.delete')}
        destructive
        loading={deleting}
        onConfirm={() => {
          if (toDelete) onDelete(toDelete.id)
          setToDelete(null)
        }}
      />
    </div>
  )
}
