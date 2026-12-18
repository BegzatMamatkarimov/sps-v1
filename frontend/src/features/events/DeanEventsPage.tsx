import { MoreVerticalIcon } from 'lucide-react'
import { useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useDeleteEvent, useEvents } from '@/api/events'
import type { EventItem, EventWhen } from '@/api/events.types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { DataTable, type Column } from '@/components/DataTable'
import { IconButton } from '@/components/IconButton'
import { PageHeader } from '@/components/PageHeader'
import { SegmentedControl } from '@/components/SegmentedControl'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { DASH, formatDate } from '@/lib/format'
import { errorText } from '@/lib/errors'
import { EventDialog } from './EventDialog'

/** /dean/events: the events catalog management. */
export function DeanEventsPage() {
  const { t } = useTranslation('events', { useSuspense: true })
  const [when, setWhen] = useState<Extract<EventWhen, 'upcoming' | 'past'>>('upcoming')
  const [search, setSearch] = useState('')
  const q = useDeferredValue(search.trim())
  const query = useEvents({ when, q: q || undefined })
  const del = useDeleteEvent()
  const [dialog, setDialog] = useState<{ event?: EventItem } | null>(null)
  const [toDelete, setToDelete] = useState<EventItem | null>(null)

  const columns: Column<EventItem>[] = [
    {
      key: 'title',
      header: t('columns.title'),
      cell: (e) => <span className="font-medium">{e.title}</span>,
      sortValue: (e) => e.title,
    },
    { key: 'type', header: t('columns.type'), cell: (e) => t(`enums:eventType.${e.type}`) },
    {
      key: 'dates',
      header: t('columns.dates'),
      sortValue: (e) => e.startDate,
      cell: (e) =>
        e.startDate === e.endDate
          ? formatDate(e.startDate)
          : `${formatDate(e.startDate)} – ${formatDate(e.endDate)}`,
    },
    {
      key: 'deadline',
      header: t('columns.deadline'),
      cell: (e) => formatDate(e.registrationDeadline),
    },
    {
      key: 'format',
      header: t('columns.format'),
      cell: (e) => (e.isOnline ? t('format.online') : (e.city ?? DASH)),
    },
    {
      key: 'actions',
      header: '',
      align: 'right',
      cell: (e) => (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <IconButton
              label={`${t('columns.actions')}: ${e.title}`}
              onClick={(ev) => ev.stopPropagation()}
            >
              <MoreVerticalIcon />
            </IconButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onSelect={() => setDialog({ event: e })}>
              {t('edit')}
            </DropdownMenuItem>
            <DropdownMenuItem variant="destructive" onSelect={() => setToDelete(e)}>
              {t('delete')}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      ),
    },
  ]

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
        actions={<Button onClick={() => setDialog({})}>{t('add')}</Button>}
      />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl
          label={t('tabsLabel')}
          value={when}
          onChange={setWhen}
          options={[
            { value: 'upcoming', label: t('tabs.upcoming') },
            { value: 'past', label: t('tabs.past') },
          ]}
        />
        <Input
          className="w-72"
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          aria-label={t('search')}
          placeholder={t('search')}
        />
      </div>
      <DataTable
        columns={columns}
        rows={query.data}
        getRowId={(e) => e.id}
        isLoading={query.isPending}
        isError={query.isError}
        onRetry={() => void query.refetch()}
        empty={{ title: t('empty') }}
      />
      {dialog && <EventDialog event={dialog.event} onClose={() => setDialog(null)} />}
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
