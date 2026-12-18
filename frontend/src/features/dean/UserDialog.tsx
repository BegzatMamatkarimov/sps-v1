import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import type { AdminUser } from '@/api/admin.types'
import { useCreateAdminUser, useUpdateAdminUser } from '@/api/adminUsers'
import { ROLES } from '@/api/common'
import { useDeanGroups } from '@/api/dean'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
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
import {
  EMPTY_USER,
  fromUser,
  toCreateInput,
  toUpdateInput,
  userSchema,
  type UserFormValues,
} from './userSchema'

const RENDERED = ['role', 'email', 'fullName', 'groupId', 'studentNumber']

interface Props {
  /** Present when editing. */
  user?: AdminUser
  onClose: () => void
  /** The one-time password of a new account, to be shown by the caller. */
  onCreated: (user: AdminUser, password: string) => void
}

/** Create and edit dialog of an account (docs/screens.md#dean-users). The role is chosen once. */
export function UserDialog({ user, onClose, onCreated }: Props) {
  const { t } = useTranslation(['dean', 'common'])
  const groups = useDeanGroups()
  const create = useCreateAdminUser()
  const update = useUpdateAdminUser(user?.id ?? '')
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<UserFormValues>({
    resolver: zodResolver(userSchema),
    defaultValues: user ? fromUser(user) : EMPTY_USER,
  })
  const role = useWatch({ control, name: 'role' })
  const err = (name: keyof UserFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }
  const fail = (e: unknown) => {
    const shown = applyFieldErrors(
      e,
      (path) => RENDERED.includes(path),
      (path, code) => setError(path as keyof UserFormValues, { message: code }),
    )
    if (!shown) toast.error(errorText(t, e))
  }

  const submit = handleSubmit((values) => {
    if (user) {
      update.mutate(toUpdateInput(values, user.isActive), {
        onSuccess: () => {
          toast.success(t('dean:users.saved'))
          onClose()
        },
        onError: fail,
      })
      return
    }
    create.mutate(toCreateInput(values), {
      onSuccess: ({ user: created, password }) => {
        toast.success(t('dean:users.created'))
        onCreated(created, password)
      },
      onError: fail,
    })
  })

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-[480px]">
        <DialogHeader>
          <DialogTitle>
            {t(user ? 'dean:users.dialog.titleEdit' : 'dean:users.dialog.titleNew')}
          </DialogTitle>
          {user && <DialogDescription>{t('dean:users.dialog.roleFixed')}</DialogDescription>}
        </DialogHeader>
        <form id="user-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <Controller
            control={control}
            name="role"
            render={({ field }) => (
              <Field data-invalid={err('role') ? true : undefined}>
                <FieldLabel htmlFor="user-role">
                  {t('dean:users.dialog.role')}
                  <span aria-hidden className="text-danger">
                    {' '}
                    *
                  </span>
                </FieldLabel>
                <Select value={field.value} onValueChange={field.onChange} disabled={!!user}>
                  <SelectTrigger id="user-role" className="w-full">
                    <SelectValue placeholder={t('dean:users.dialog.rolePlaceholder')} />
                  </SelectTrigger>
                  <SelectContent>
                    {ROLES.map((r) => (
                      <SelectItem key={r} value={r}>
                        {t(`common:roles.${r}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {err('role') && <FieldError>{err('role')}</FieldError>}
              </Field>
            )}
          />
          <TextField
            label={t('dean:users.dialog.fullName')}
            required
            error={err('fullName')}
            {...register('fullName')}
          />
          <TextField
            label={t('dean:users.dialog.email')}
            type="email"
            autoComplete="off"
            required
            error={err('email')}
            {...register('email')}
          />
          {role === 'STUDENT' && (
            <>
              <Controller
                control={control}
                name="groupId"
                render={({ field }) => (
                  <Field data-invalid={err('groupId') ? true : undefined}>
                    <FieldLabel htmlFor="user-group">
                      {t('dean:users.dialog.group')}
                      <span aria-hidden className="text-danger">
                        {' '}
                        *
                      </span>
                    </FieldLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <SelectTrigger id="user-group" className="w-full">
                        <SelectValue placeholder={t('dean:users.dialog.groupPlaceholder')} />
                      </SelectTrigger>
                      <SelectContent>
                        {(groups.data ?? []).map((g) => (
                          <SelectItem key={g.id} value={g.id}>
                            {g.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    {err('groupId') && <FieldError>{err('groupId')}</FieldError>}
                  </Field>
                )}
              />
              <TextField
                label={t('dean:users.dialog.studentNumber')}
                required
                error={err('studentNumber')}
                {...register('studentNumber')}
              />
            </>
          )}
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dean:users.dialog.cancel')}
          </Button>
          <Button type="submit" form="user-form" loading={create.isPending || update.isPending}>
            {t(user ? 'dean:users.dialog.save' : 'dean:users.dialog.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
