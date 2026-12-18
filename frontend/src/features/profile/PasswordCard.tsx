import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useChangePassword } from '@/api/auth'
import { ApiError } from '@/api/client'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { errorText, fieldErrorText } from '@/lib/errors'
import { passwordSchema, type PasswordValues } from './passwordSchema'

const EMPTY: PasswordValues = { currentPassword: '', newPassword: '', repeatPassword: '' }

/** Change password: inline errors, spinner while pending, toast and a cleared form on success. */
export function PasswordCard() {
  const { t } = useTranslation('profile')
  const change = useChangePassword()
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors },
  } = useForm<PasswordValues>({ resolver: zodResolver(passwordSchema), defaultValues: EMPTY })

  const err = (name: keyof PasswordValues) => {
    const code = errors[name]?.message
    if (!code) return undefined
    return name === 'currentPassword' && code === 'invalid'
      ? t('password.wrongCurrent')
      : fieldErrorText(t, code)
  }

  const submit = handleSubmit(({ currentPassword, newPassword }) =>
    change.mutate(
      { currentPassword, newPassword },
      {
        onSuccess: () => {
          reset(EMPTY)
          toast.success(t('password.changed'))
        },
        onError: (e) => {
          if (e instanceof ApiError && e.status === 422) {
            for (const [field, code] of Object.entries(e.fields)) {
              if (field === 'currentPassword' || field === 'newPassword')
                setError(field, { message: code })
            }
          } else {
            toast.error(errorText(t, e))
          }
        },
      },
    ),
  )

  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('password.title')}</h2>
      </CardHeader>
      <CardContent>
        <form onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t('password.current')}
            type="password"
            autoComplete="current-password"
            error={err('currentPassword')}
            {...register('currentPassword')}
          />
          <TextField
            label={t('password.new')}
            type="password"
            autoComplete="new-password"
            hint={t('password.newHint')}
            error={err('newPassword')}
            {...register('newPassword')}
          />
          <TextField
            label={t('password.repeat')}
            type="password"
            autoComplete="new-password"
            error={err('repeatPassword')}
            {...register('repeatPassword')}
          />
          <Button type="submit" size="form" className="self-start" loading={change.isPending}>
            {t('password.submit')}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
