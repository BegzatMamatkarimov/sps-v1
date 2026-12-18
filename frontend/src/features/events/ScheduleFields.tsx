import { Controller, useWatch, type Control, type UseFormRegister } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { TextField } from '@/components/TextField'
import { Switch } from '@/components/ui/switch'
import type { EventFormValues } from './eventSchema'

interface Props {
  control: Control<EventFormValues>
  register: UseFormRegister<EventFormValues>
  err: (name: keyof EventFormValues) => string | undefined
}

/** Dates, the deadline, online/city and the link of an event. */
export function ScheduleFields({ control, register, err }: Props) {
  const { t } = useTranslation('events')
  const online = useWatch({ control, name: 'isOnline' })
  return (
    <>
      <div className="grid gap-4 sm:grid-cols-2">
        <TextField
          label={t('dialog.startDate')}
          type="date"
          required
          error={err('startDate')}
          {...register('startDate')}
        />
        <TextField
          label={t('dialog.endDate')}
          type="date"
          required
          error={err('endDate')}
          {...register('endDate')}
        />
      </div>
      <TextField
        label={t('dialog.deadline')}
        type="date"
        error={err('registrationDeadline')}
        {...register('registrationDeadline')}
      />
      <Controller
        control={control}
        name="isOnline"
        render={({ field }) => (
          <div className="flex items-center justify-between">
            <label htmlFor="event-online" className="text-label">
              {t('dialog.online')}
            </label>
            <Switch id="event-online" checked={field.value} onCheckedChange={field.onChange} />
          </div>
        )}
      />
      {!online && <TextField label={t('dialog.city')} error={err('city')} {...register('city')} />}
      <TextField
        label={t('dialog.url')}
        hint={t('dialog.urlHint')}
        inputMode="url"
        error={err('url')}
        {...register('url')}
      />
    </>
  )
}
