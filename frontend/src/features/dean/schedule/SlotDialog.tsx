import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useState } from 'react'
import { toast } from 'sonner'
import { useScheduleMutations } from '@/api/schedule'
import type { ScheduleSlot } from '@/api/schedule.types'
import { ApiError } from '@/api/client'
import type { StructOffering } from '@/api/structure.types'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { applyFieldErrors, errorText, fieldErrorText } from '@/lib/errors'
import { emptySlot, slotSchema, slotToForm, toSlotInput, type SlotFormValues } from './slotSchema'

interface Props {
  /** The slot being edited; for a new one only `weekday` is used. */
  slot?: ScheduleSlot
  weekday: number
  offerings: StructOffering[]
  onClose: () => void
}

/** What the server found busy, as "group, room"; empty when the 409 names no blockers. */
function busyList(t: (key: string) => string, error: unknown): string {
  if (!(error instanceof ApiError) || error.status !== 409) return ''
  return Object.entries(error.blockers)
    .filter(([, n]) => n > 0)
    .map(([kind]) => t(`dean.overlap.${kind}`))
    .join(', ')
}

/** Create and edit dialog of a lesson. An overlap (409) is shown inside the dialog, not as a toast. */
export function SlotDialog({ slot, weekday, offerings, onClose }: Props) {
  const { t } = useTranslation(['schedule', 'errors', 'common'])
  const { create, update } = useScheduleMutations()
  const [overlap, setOverlap] = useState('')
  const {
    control,
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<SlotFormValues>({
    resolver: zodResolver(slotSchema),
    defaultValues: slot ? slotToForm(slot) : emptySlot(weekday),
  })
  const err = (name: keyof SlotFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }
  const pending = create.isPending || update.isPending

  const submit = handleSubmit((values) => {
    setOverlap('')
    const input = toSlotInput(values)
    const done = {
      onSuccess: () => {
        toast.success(t(slot ? 'schedule:dean.saved' : 'schedule:dean.created'))
        onClose()
      },
      onError: (e: unknown) => {
        const busy = busyList(t, e)
        if (busy) return setOverlap(t('schedule:dean.overlap.message', { list: busy }))
        const shown = applyFieldErrors(
          e,
          (path) => path in values,
          (path, code) => setError(path as keyof SlotFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    }
    if (slot) update.mutate({ id: slot.id, input }, done)
    else create.mutate(input, done)
  })

  const d = (key: string) => t(`schedule:dean.dialog.${key}`)
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-[480px]">
        <DialogHeader>
          <DialogTitle>{d(slot ? 'titleEdit' : 'titleNew')}</DialogTitle>
        </DialogHeader>
        <form id="slot-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          {overlap && (
            <p role="alert" className="text-danger text-sm">
              {overlap}
            </p>
          )}
          <Controller
            control={control}
            name="offeringId"
            render={({ field }) => (
              <Field data-invalid={errors.offeringId ? true : undefined}>
                <FieldLabel htmlFor="slot-offering">{d('offering')}</FieldLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger id="slot-offering" className="w-full">
                    <SelectValue placeholder={d('choose')} />
                  </SelectTrigger>
                  <SelectContent>
                    {offerings.map((o) => (
                      <SelectItem key={o.id} value={o.id}>
                        {`${o.subject.name} · ${o.group.name} · ${o.teacher.name}`}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {err('offeringId') && <FieldError>{err('offeringId')}</FieldError>}
              </Field>
            )}
          />
          <Controller
            control={control}
            name="weekday"
            render={({ field }) => (
              <Field>
                <FieldLabel htmlFor="slot-weekday">{d('weekday')}</FieldLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger id="slot-weekday" className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {[1, 2, 3, 4, 5, 6].map((n) => (
                      <SelectItem key={n} value={String(n)}>
                        {t(`schedule:weekdays.${n}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
            )}
          />
          <div className="grid grid-cols-2 gap-3">
            <TextField
              label={d('startsAt')}
              type="time"
              required
              error={err('startsAt')}
              {...register('startsAt')}
            />
            <TextField
              label={d('endsAt')}
              type="time"
              required
              error={err('endsAt')}
              {...register('endsAt')}
            />
          </div>
          <TextField label={d('room')} error={err('room')} {...register('room')} />
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('schedule:dean.cancel')}
          </Button>
          <Button type="submit" form="slot-form" loading={pending}>
            {t('schedule:dean.save')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
