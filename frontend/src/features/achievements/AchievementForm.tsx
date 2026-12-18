import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { toast } from 'sonner'
import { useCreateAchievement, useUpdateAchievement } from '@/api/achievements'
import type { Achievement } from '@/api/achievements.types'
import { useEvent } from '@/api/events'
import type { EventItem } from '@/api/events.types'
import { Button } from '@/components/ui/button'
import { applyFieldErrors, errorText } from '@/lib/errors'
import {
  achievementSchema,
  EMPTY_VALUES,
  todayISO,
  type AchievementFormValues,
} from './achievementSchema'
import { BasicsSection } from './BasicsSection'
import { fromAchievement, toInput } from './toInput'
import { HackathonSection } from './HackathonSection'
import { ProofSection } from './ProofSection'

interface Props {
  /** Present in edit mode. */
  achievement?: Achievement
  /** `?eventId=` of the events catalog ("I took part"). */
  prefillEventId?: string
}

// Fields that have an input; a 422 on anything else (file, event) becomes a toast.
const RENDERED = ['type', 'title', 'date', 'level', 'description']
const isRendered = (path: string) => RENDERED.includes(path) || path.startsWith('hackathon.')

/** Create and edit form of an achievement (docs/screens.md#achievement-form). */
export function AchievementForm({ achievement, prefillEventId }: Props) {
  const { t } = useTranslation('achievements')
  const navigate = useNavigate()
  const create = useCreateAchievement()
  const update = useUpdateAchievement(achievement?.id ?? '')
  const edit = !!achievement
  const {
    register,
    control,
    handleSubmit,
    setValue,
    getValues,
    setError,
    formState: { errors },
  } = useForm<AchievementFormValues>({
    resolver: zodResolver(achievementSchema),
    defaultValues: achievement ? fromAchievement(achievement) : EMPTY_VALUES,
  })
  const type = useWatch({ control, name: 'type' })
  const [uploading, setUploading] = useState(false)
  const pending = create.isPending || update.isPending

  // Choosing a catalog event fills the title, the type and the date, but never overwrites what is typed.
  function applyEvent(ev: EventItem | undefined) {
    if (!ev) return
    if (!getValues('title')) setValue('title', ev.title)
    if (!getValues('type') && (ev.type === 'HACKATHON' || ev.type === 'OLYMPIAD'))
      setValue('type', ev.type)
    if (!getValues('date') && ev.endDate <= todayISO()) setValue('date', ev.endDate)
  }
  const prefill = useEvent(prefillEventId)
  useEffect(() => {
    if (prefill.data && !edit) {
      setValue('eventId', prefill.data.id)
      applyEvent(prefill.data)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [prefill.data])

  const submit = handleSubmit((values) => {
    const input = toInput(values)
    const mutation = edit ? update : create
    mutation.mutate(input, {
      onSuccess: () => {
        toast.success(edit ? t('form.saved') : t('form.sent'))
        navigate('/student/achievements')
      },
      onError: (e) => {
        const shown = applyFieldErrors(e, isRendered, (path, code) =>
          setError(path as keyof AchievementFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    })
  })

  return (
    <form onSubmit={submit} noValidate className="mx-auto flex max-w-[640px] flex-col gap-6">
      {achievement?.status === 'REJECTED' && (
        <p className="bg-warning/12 rounded-md px-3 py-2 text-sm">{t('form.rejectedNote')}</p>
      )}
      <BasicsSection control={control} register={register} errors={errors} />

      {type === 'HACKATHON' && (
        <HackathonSection control={control} register={register} errors={errors} />
      )}
      <ProofSection
        control={control}
        initialFile={achievement?.file ?? null}
        onEvent={applyEvent}
        onUploadingChange={setUploading}
      />

      <div className="flex justify-end gap-2">
        <Button asChild variant="secondary" size="form">
          <Link to={edit ? `/student/achievements/${achievement.id}` : '/student/achievements'}>
            {t('form.cancel')}
          </Link>
        </Button>
        <Button type="submit" size="form" loading={pending} disabled={uploading}>
          {edit ? t('form.save') : t('form.submit')}
        </Button>
      </div>
    </form>
  )
}
