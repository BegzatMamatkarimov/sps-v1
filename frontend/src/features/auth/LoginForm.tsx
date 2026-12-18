import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useLogin } from '@/api/auth'
import { ApiError } from '@/api/client'
import type { User } from '@/api/common'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import { errorText, fieldErrorText } from '@/lib/errors'
import { DemoAccounts } from './DemoAccounts'
import { DEMO_PASSWORD, demoAccountsEnabled } from './demoAccounts'
import { loginSchema, type LoginValues } from './loginSchema'
import { PasswordField } from './PasswordField'

export function LoginForm({ onSuccess }: { onSuccess: (user: User) => void }) {
  const { t } = useTranslation()
  const login = useLogin()
  const {
    register,
    handleSubmit,
    setValue,
    setError,
    formState: { errors },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  })

  const fieldError = (name: keyof LoginValues) => {
    const code = errors[name]?.message
    return code ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) =>
    login.mutate(values, {
      onSuccess: (res) => onSuccess(res.user),
      onError: (e) => {
        // field-level answers of the server (422) go under the fields, everything else above the button
        if (e instanceof ApiError && e.status === 422) {
          for (const [field, code] of Object.entries(e.fields)) {
            if (field === 'email' || field === 'password') setError(field, { message: code })
          }
        }
      },
    }),
  )

  function pick(email: string) {
    setValue('email', email, { shouldValidate: true })
    setValue('password', DEMO_PASSWORD, { shouldValidate: true })
  }

  const formError = login.error && !(login.error instanceof ApiError && login.error.status === 422)
  return (
    <>
      <form onSubmit={submit} noValidate className="flex flex-col gap-4">
        <TextField
          label={t('auth:email')}
          type="email"
          autoComplete="username"
          error={fieldError('email')}
          {...register('email')}
        />
        <PasswordField
          label={t('auth:password')}
          autoComplete="current-password"
          error={fieldError('password')}
          {...register('password')}
        />
        {formError && (
          <p role="alert" className="text-danger text-sm">
            {errorText(t, login.error)}
          </p>
        )}
        <Button type="submit" size="form" className="w-full" loading={login.isPending}>
          {t('auth:signIn')}
        </Button>
      </form>
      {demoAccountsEnabled() && <DemoAccounts onPick={pick} />}
    </>
  )
}
