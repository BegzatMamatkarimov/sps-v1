import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { usePutSetting } from '@/api/settings'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import { errorText, fieldErrorText } from '@/lib/errors'
import { ApiError } from '@/api/client'
import { NUMBER_SETTINGS, type NumberSettingKey } from './fields'
import { parseNumber } from './scale'

type Values = Record<string, string>

interface Props {
  settingKey: NumberSettingKey
  /** The stored value; the form restarts from it after every save. */
  value: Record<string, number>
}

const SUM_TOLERANCE = 1e-6

/** One form per numeric setting (weights, risk, rating) with its own Save. */
export function NumbersTab({ settingKey, value }: Props) {
  const { t } = useTranslation(['dean', 'errors'])
  const fields = NUMBER_SETTINGS[settingKey]
  const [whole, setWhole] = useState(false) // the server refused the combination, not one field
  const save = usePutSetting(settingKey)
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<Values>({
    defaultValues: Object.fromEntries(fields.map((f) => [f, String(value[f] ?? '')])),
  })
  const typed = useWatch({ control })
  const sum = fields.reduce((acc, f) => acc + (parseNumber(typed[f] ?? '') ?? 0), 0)
  const weightsOff = settingKey === 'score_weights' && Math.abs(sum - 1) > SUM_TOLERANCE

  const submit = handleSubmit((values) => {
    const body: Record<string, number> = {}
    let ok = true
    for (const f of fields) {
      const n = parseNumber(values[f] ?? '')
      if (n === null) {
        setError(f, { message: 'invalid' })
        ok = false
      } else body[f] = n
    }
    if (!ok) return
    setWhole(false)
    save.mutate(body, {
      onSuccess: () => toast.success(t('dean:settings.saved')),
      onError: (e) => {
        if (e instanceof ApiError && e.status === 422) {
          for (const [path, code] of Object.entries(e.fields)) {
            const name = path.replace(/^value\.?/, '')
            if (name) setError(name, { message: code })
            else setWhole(true)
          }
          return
        }
        toast.error(errorText(t, e))
      },
    })
  })

  const hint = (f: string) =>
    settingKey === 'score_weights'
      ? undefined
      : t(`dean:settings.hints.${settingKey}.${f}`, { defaultValue: '' }) || undefined

  return (
    <form onSubmit={submit} noValidate className="flex max-w-xl flex-col gap-4">
      <p className="text-caption">
        {t(`dean:settings.intro.${settingKey === 'score_weights' ? 'weights' : settingKey}`)}
      </p>
      {fields.map((f) => (
        <TextField
          key={f}
          label={t(`dean:settings.fields.${settingKey}.${f}`)}
          inputMode="decimal"
          hint={hint(f)}
          error={errors[f]?.message ? fieldErrorText(t, errors[f].message) : undefined}
          {...register(f)}
        />
      ))}
      {settingKey === 'score_weights' && (
        <p role="status" className={weightsOff ? 'text-danger text-sm' : 'text-caption'}>
          {weightsOff
            ? t('dean:settings.weightsSumBad')
            : t('dean:settings.weightsSum', { sum: Math.round(sum * 1e6) / 1e6 })}
        </p>
      )}
      {whole && (
        <p role="alert" className="text-danger text-sm">
          {t('dean:settings.errors.value')}
        </p>
      )}
      <div>
        <Button type="submit" loading={save.isPending} disabled={weightsOff}>
          {t('dean:settings.save')}
        </Button>
      </div>
    </form>
  )
}
