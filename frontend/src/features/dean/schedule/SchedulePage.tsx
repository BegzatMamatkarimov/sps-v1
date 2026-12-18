import { CalendarDaysIcon, PlusIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useAdminUsers } from '@/api/adminUsers'
import { useDeanGroups } from '@/api/dean'
import { useDeanSchedule, useScheduleMutations } from '@/api/schedule'
import type { ScheduleSlot } from '@/api/schedule.types'
import { useSemesters } from '@/api/student'
import { useDeanOfferings } from '@/api/structure'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { QueryBoundary } from '@/components/QueryBoundary'
import { SegmentedControl } from '@/components/SegmentedControl'
import { Skeleton } from '@/components/ui/skeleton'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { errorText } from '@/lib/errors'
import { clock } from '@/lib/week'
import { toast } from 'sonner'
import { DayColumns } from '../../schedule/DayColumns'
import { SlotCard } from '../../schedule/SlotCard'
import { RowMenu } from '../structure/RowMenu'
import { SlotDialog } from './SlotDialog'

type Mode = 'group' | 'teacher'

/** `/dean/schedule`: the weekly pattern of one group or one teacher, editable. */
export function DeanSchedulePage() {
  const { t } = useTranslation(['schedule', 'common'])
  const [mode, setMode] = useState<Mode>('group')
  const [target, setTarget] = useState('')
  const groups = useDeanGroups()
  const teachers = useAdminUsers({ role: 'TEACHER', isActive: true, page: 1, limit: 100 })
  const semesters = useSemesters()
  const current = semesters.data?.find((s) => s.isCurrent)
  const offerings = useDeanOfferings({ semesterId: current?.id }, { enabled: Boolean(current) })
  const query = useDeanSchedule(mode === 'group' ? { groupId: target } : { teacherId: target })
  const { remove } = useScheduleMutations()
  const [dialog, setDialog] = useState<{ slot?: ScheduleSlot; weekday: number } | null>(null)
  const [toDelete, setToDelete] = useState<ScheduleSlot | null>(null)

  const choices =
    mode === 'group'
      ? (groups.data ?? []).map((g) => ({ id: g.id, label: g.name }))
      : (teachers.data?.items ?? []).map((u) => ({ id: u.id, label: u.fullName }))
  const usable = (offerings.data ?? []).filter((o) =>
    mode === 'group' ? o.group.id === target : o.teacher.id === target,
  )
  const switchMode = (next: Mode) => {
    setMode(next)
    setTarget('')
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('schedule:dean.title')} description={t('schedule:dean.description')} />
      <div className="flex flex-wrap items-end gap-3">
        <SegmentedControl<Mode>
          label={t('schedule:dean.mode')}
          value={mode}
          onChange={switchMode}
          options={[
            { value: 'group', label: t('schedule:dean.byGroup') },
            { value: 'teacher', label: t('schedule:dean.byTeacher') },
          ]}
        />
        <Select value={target} onValueChange={setTarget}>
          <SelectTrigger className="w-64" aria-label={t(`schedule:dean.pick.${mode}`)}>
            <SelectValue placeholder={t(`schedule:dean.pick.${mode}`)} />
          </SelectTrigger>
          <SelectContent>
            {choices.map((c) => (
              <SelectItem key={c.id} value={c.id}>
                {c.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {groups.isError || teachers.isError || semesters.isError || offerings.isError ? (
        <ErrorState
          onRetry={() => {
            void groups.refetch()
            void teachers.refetch()
            void semesters.refetch()
            void offerings.refetch()
          }}
        />
      ) : !target ? (
        <EmptyState icon={<CalendarDaysIcon />} title={t('schedule:dean.pickFirst')} />
      ) : (
        <QueryBoundary query={query} skeleton={<Skeleton className="h-64 w-full" />}>
          {(slots) => (
            <>
              {slots.length === 0 && (
                <p className="text-muted-foreground">{t('schedule:dean.emptyPattern')}</p>
              )}
              <DayColumns
                slots={slots}
                renderSlot={(s) => (
                  <SlotCard
                    slot={s}
                    detail={mode === 'group' ? s.teacher.name : s.group?.name}
                    actions={
                      <RowMenu
                        name={`${s.subject.name} ${clock(s.startsAt)}`}
                        onEdit={() => setDialog({ slot: s, weekday: s.weekday })}
                        onDelete={() => setToDelete(s)}
                      />
                    }
                  />
                )}
                dayAction={(weekday) => (
                  <Button
                    size="sm"
                    variant="ghost"
                    aria-label={t('schedule:dean.addTo', {
                      day: t(`schedule:weekdays.${weekday}`),
                    })}
                    onClick={() => setDialog({ weekday })}
                  >
                    <PlusIcon aria-hidden />
                  </Button>
                )}
              />
            </>
          )}
        </QueryBoundary>
      )}

      {dialog && (
        <SlotDialog
          slot={dialog.slot}
          weekday={dialog.weekday}
          offerings={usable}
          onClose={() => setDialog(null)}
        />
      )}
      <ConfirmDialog
        open={toDelete !== null}
        onOpenChange={(open) => !open && setToDelete(null)}
        title={t('schedule:dean.confirm.title')}
        description={toDelete ? `${toDelete.subject.name}, ${clock(toDelete.startsAt)}` : undefined}
        confirmLabel={t('schedule:dean.confirm.confirm')}
        destructive
        loading={remove.isPending}
        onConfirm={() =>
          toDelete &&
          remove.mutate(toDelete.id, {
            onSuccess: () => {
              toast.success(t('schedule:dean.deleted'))
              setToDelete(null)
            },
            onError: (e) => toast.error(errorText(t, e)),
          })
        }
      />
    </div>
  )
}
