import { Controller, type Control, type FieldErrors, type UseFormRegister } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { TextField } from '@/components/TextField'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { fieldErrorText } from '@/lib/errors'
import { LEVELS, TYPES, todayISO, type AchievementFormValues } from './achievementSchema'

interface Props {
  control: Control<AchievementFormValues>
  register: UseFormRegister<AchievementFormValues>
  errors: FieldErrors<AchievementFormValues>
}

/** Type, title, date, level and description of an achievement. */
export function BasicsSection({ control, register, errors }: Props) {
  const { t } = useTranslation('achievements')
  const err = (name: 'type' | 'title' | 'date' | 'level' | 'description') => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('form.sections.basics')}</h2>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <Controller
          control={control}
          name="type"
          render={({ field }) => (
            <Field data-invalid={err('type') ? true : undefined}>
              <FieldLabel htmlFor="achievement-type">
                {t('form.fields.type')}
                <span aria-hidden className="text-danger">
                  {' '}
                  *
                </span>
              </FieldLabel>
              <Select value={field.value} onValueChange={field.onChange}>
                <SelectTrigger
                  id="achievement-type"
                  className="w-full"
                  aria-invalid={!!err('type') || undefined}
                >
                  <SelectValue placeholder={t('form.fields.typePlaceholder')} />
                </SelectTrigger>
                <SelectContent>
                  {TYPES.map((x) => (
                    <SelectItem key={x} value={x}>
                      {t(`enums:achievementType.${x}`)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {err('type') && <FieldError>{err('type')}</FieldError>}
            </Field>
          )}
        />
        <TextField
          label={t('form.fields.title')}
          required
          error={err('title')}
          {...register('title')}
        />
        <TextField
          label={t('form.fields.date')}
          type="date"
          required
          max={todayISO()}
          error={err('date')}
          {...register('date')}
        />
        <Controller
          control={control}
          name="level"
          render={({ field }) => (
            <Field data-invalid={err('level') ? true : undefined}>
              <FieldLabel htmlFor="achievement-level">
                {t('form.fields.level')}
                <span aria-hidden className="text-danger">
                  {' '}
                  *
                </span>
              </FieldLabel>
              <Select value={field.value} onValueChange={field.onChange}>
                <SelectTrigger
                  id="achievement-level"
                  className="w-full"
                  aria-invalid={!!err('level') || undefined}
                >
                  <SelectValue placeholder={t('form.fields.levelPlaceholder')} />
                </SelectTrigger>
                <SelectContent>
                  {LEVELS.map((x) => (
                    <SelectItem key={x} value={x}>
                      {t(`form.fields.levels.${x}`)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {err('level') && <FieldError>{err('level')}</FieldError>}
            </Field>
          )}
        />
        <Field data-invalid={err('description') ? true : undefined}>
          <FieldLabel htmlFor="achievement-description">{t('form.fields.description')}</FieldLabel>
          <Textarea id="achievement-description" rows={4} {...register('description')} />
          {err('description') && <FieldError>{err('description')}</FieldError>}
        </Field>
      </CardContent>
    </Card>
  )
}
