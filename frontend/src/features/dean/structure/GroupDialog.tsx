import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useAdminUsers } from '@/api/adminUsers'
import type { DeanGroupInfo } from '@/api/staff.types'
import { groupsApi } from '@/api/structure'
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
import { EMPTY_GROUP, groupSchema, toGroupInput, type GroupFormValues } from './schemas'

const NONE = 'none'
const COURSES = ['1', '2', '3', '4']

interface Props {
  group?: DeanGroupInfo
  onClose: () => void
}

/** Create and edit dialog of a group. */
export function GroupDialog({ group, onClose }: Props) {
  const { t } = useTranslation(['dean', 'errors'])
  const advisors = useAdminUsers({ role: 'ADVISOR', isActive: true, page: 1, limit: 100 })
  const advisorList = advisors.data?.items ?? []
  // The current advisor stays selectable even when the account was deactivated since.
  const advisorChoices =
    group?.advisorId && !advisorList.some((a) => a.id === group.advisorId)
      ? [{ id: group.advisorId, fullName: group.advisorName ?? '' }, ...advisorList]
      : advisorList
  const create = groupsApi.useCreate()
  const update = groupsApi.useUpdate(group?.id ?? '')
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<GroupFormValues>({
    resolver: zodResolver(groupSchema),
    defaultValues: group
      ? { name: group.name, course: String(group.course), advisorId: group.advisorId ?? '' }
      : EMPTY_GROUP,
  })
  const err = (name: keyof GroupFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) => {
    const mutation = group ? update : create
    mutation.mutate(toGroupInput(values), {
      onSuccess: () => {
        toast.success(t(group ? 'dean:structure.saved' : 'dean:structure.created'))
        onClose()
      },
      onError: (e) => {
        const shown = applyFieldErrors(
          e,
          (path) => path in values,
          (path, code) => setError(path as keyof GroupFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    })
  })

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>
            {t(
              group
                ? 'dean:structure.groups.dialog.titleEdit'
                : 'dean:structure.groups.dialog.titleNew',
            )}
          </DialogTitle>
        </DialogHeader>
        <form id="group-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t('dean:structure.groups.dialog.name')}
            required
            error={err('name')}
            {...register('name')}
          />
          <Controller
            control={control}
            name="course"
            render={({ field }) => (
              <Field data-invalid={err('course') ? true : undefined}>
                <FieldLabel htmlFor="group-course">
                  {t('dean:structure.groups.dialog.course')}
                  <span aria-hidden className="text-danger">
                    {' '}
                    *
                  </span>
                </FieldLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger id="group-course" className="w-full">
                    <SelectValue
                      placeholder={t('dean:structure.groups.dialog.coursePlaceholder')}
                    />
                  </SelectTrigger>
                  <SelectContent>
                    {COURSES.map((c) => (
                      <SelectItem key={c} value={c}>
                        {c}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {err('course') && <FieldError>{err('course')}</FieldError>}
              </Field>
            )}
          />
          <Controller
            control={control}
            name="advisorId"
            render={({ field }) => (
              <Field data-invalid={err('advisorId') ? true : undefined}>
                <FieldLabel htmlFor="group-advisor">
                  {t('dean:structure.groups.dialog.advisor')}
                </FieldLabel>
                <Select
                  value={field.value || NONE}
                  onValueChange={(v) => field.onChange(v === NONE ? '' : v)}
                >
                  <SelectTrigger id="group-advisor" className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={NONE}>
                      {t('dean:structure.groups.dialog.advisorNone')}
                    </SelectItem>
                    {advisorChoices.map((a) => (
                      <SelectItem key={a.id} value={a.id}>
                        {a.fullName}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {err('advisorId') && <FieldError>{err('advisorId')}</FieldError>}
              </Field>
            )}
          />
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dean:structure.cancel')}
          </Button>
          <Button type="submit" form="group-form" loading={create.isPending || update.isPending}>
            {t(group ? 'dean:structure.save' : 'dean:structure.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
