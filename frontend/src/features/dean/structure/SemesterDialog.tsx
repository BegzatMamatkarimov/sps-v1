import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import type { Semester } from '@/api/student.types'
import { semestersApi } from '@/api/structure'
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
import { Switch } from '@/components/ui/switch'
import { applyFieldErrors, errorText, fieldErrorText } from '@/lib/errors'
import { EMPTY_SEMESTER, semesterSchema, toSemesterInput, type SemesterFormValues } from './schemas'

interface Props {
  semester?: Semester
  onClose: () => void
}

/** Create and edit dialog of a semester. Switching "current" moves the flag on the server in one step. */
export function SemesterDialog({ semester, onClose }: Props) {
  const { t } = useTranslation(['dean', 'errors'])
  const create = semestersApi.useCreate()
  const update = semestersApi.useUpdate(semester?.id ?? '')
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<SemesterFormValues>({
    resolver: zodResolver(semesterSchema),
    defaultValues: semester
      ? {
          name: semester.name,
          startDate: semester.startDate,
          endDate: semester.endDate,
          isCurrent: semester.isCurrent,
        }
      : EMPTY_SEMESTER,
  })
  const err = (name: keyof SemesterFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) => {
    const mutation = semester ? update : create
    mutation.mutate(toSemesterInput(values), {
      onSuccess: () => {
        toast.success(t(semester ? 'dean:structure.saved' : 'dean:structure.created'))
        onClose()
      },
      onError: (e) => {
        const shown = applyFieldErrors(
          e,
          (path) => path in values,
          (path, code) => setError(path as keyof SemesterFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    })
  })

  // the current semester stays current: another semester has to be made current instead
  const lockedCurrent = semester?.isCurrent === true

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>
            {t(
              semester
                ? 'dean:structure.semesters.dialog.titleEdit'
                : 'dean:structure.semesters.dialog.titleNew',
            )}
          </DialogTitle>
          <DialogDescription>
            {t('dean:structure.semesters.dialog.isCurrentHint')}
          </DialogDescription>
        </DialogHeader>
        <form id="semester-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t('dean:structure.semesters.dialog.name')}
            required
            error={err('name')}
            {...register('name')}
          />
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label={t('dean:structure.semesters.dialog.startDate')}
              type="date"
              required
              error={err('startDate')}
              {...register('startDate')}
            />
            <TextField
              label={t('dean:structure.semesters.dialog.endDate')}
              type="date"
              required
              error={err('endDate')}
              {...register('endDate')}
            />
          </div>
          <Controller
            control={control}
            name="isCurrent"
            render={({ field }) => (
              <div className="flex items-center justify-between">
                <label htmlFor="semester-current" className="text-label">
                  {t('dean:structure.semesters.dialog.isCurrent')}
                </label>
                <Switch
                  id="semester-current"
                  checked={field.value}
                  disabled={lockedCurrent}
                  onCheckedChange={field.onChange}
                />
              </div>
            )}
          />
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dean:structure.cancel')}
          </Button>
          <Button type="submit" form="semester-form" loading={create.isPending || update.isPending}>
            {t(semester ? 'dean:structure.save' : 'dean:structure.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
