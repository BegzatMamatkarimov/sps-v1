import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useCreateEvent, useUpdateEvent } from '@/api/events'
import type { EventItem } from '@/api/events.types'
import { TagInput } from '@/components/TagInput'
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
import { Textarea } from '@/components/ui/textarea'
import { applyFieldErrors, errorText, fieldErrorText } from '@/lib/errors'
import { EMPTY_EVENT, EVENT_TYPES, eventSchema, type EventFormValues } from './eventSchema'
import { ScheduleFields } from './ScheduleFields'
import { fromEvent, toEventInput } from './toEventInput'

const RENDERED = [
  'type',
  'title',
  'organizer',
  'description',
  'startDate',
  'endDate',
  'registrationDeadline',
  'isOnline',
  'city',
  'url',
  'tags',
]

interface Props {
  /** Present when editing. */
  event?: EventItem
  onClose: () => void
}

/** Create and edit dialog of an event (docs/screens.md#dean-events). */
export function EventDialog({ event, onClose }: Props) {
  const { t } = useTranslation('events')
  const create = useCreateEvent()
  const update = useUpdateEvent(event?.id ?? '')
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<EventFormValues>({
    resolver: zodResolver(eventSchema),
    defaultValues: event ? fromEvent(event) : EMPTY_EVENT,
  })
  const err = (name: keyof EventFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) => {
    const mutation = event ? update : create
    mutation.mutate(toEventInput(values), {
      onSuccess: () => {
        toast.success(t(event ? 'saved' : 'created'))
        onClose()
      },
      onError: (e) => {
        const shown = applyFieldErrors(
          e,
          (path) => RENDERED.includes(path),
          (path, code) => setError(path as keyof EventFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    })
  })

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-[560px]">
        <DialogHeader>
          <DialogTitle>{t(event ? 'dialog.titleEdit' : 'dialog.titleNew')}</DialogTitle>
        </DialogHeader>
        <form id="event-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <Controller
            control={control}
            name="type"
            render={({ field }) => (
              <Field data-invalid={err('type') ? true : undefined}>
                <FieldLabel htmlFor="event-type">
                  {t('dialog.type')}
                  <span aria-hidden className="text-danger">
                    {' '}
                    *
                  </span>
                </FieldLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger id="event-type" className="w-full">
                    <SelectValue placeholder={t('dialog.typePlaceholder')} />
                  </SelectTrigger>
                  <SelectContent>
                    {EVENT_TYPES.map((x) => (
                      <SelectItem key={x} value={x}>
                        {t(`enums:eventType.${x}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {err('type') && <FieldError>{err('type')}</FieldError>}
              </Field>
            )}
          />
          <TextField
            label={t('dialog.name')}
            required
            error={err('title')}
            {...register('title')}
          />
          <TextField
            label={t('dialog.organizer')}
            required
            error={err('organizer')}
            {...register('organizer')}
          />
          <Field data-invalid={err('description') ? true : undefined}>
            <FieldLabel htmlFor="event-description">{t('dialog.description')}</FieldLabel>
            <Textarea id="event-description" rows={3} {...register('description')} />
            {err('description') && <FieldError>{err('description')}</FieldError>}
          </Field>
          <ScheduleFields control={control} register={register} err={err} />
          <Field data-invalid={err('tags') ? true : undefined}>
            <FieldLabel>{t('dialog.tags')}</FieldLabel>
            <Controller
              control={control}
              name="tags"
              render={({ field }) => (
                <TagInput
                  label={t('dialog.tags')}
                  placeholder={t('dialog.tagsHint')}
                  value={field.value}
                  onChange={field.onChange}
                  max={8}
                />
              )}
            />
            {err('tags') && <FieldError>{err('tags')}</FieldError>}
          </Field>
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dialog.cancel')}
          </Button>
          <Button type="submit" form="event-form" loading={create.isPending || update.isPending}>
            {t('dialog.save')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
