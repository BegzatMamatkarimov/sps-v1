import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { subjectsApi } from '@/api/structure'
import type { Subject } from '@/api/structure.types'
import { TextField } from '@/components/TextField'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { applyFieldErrors, errorText, fieldErrorText } from '@/lib/errors'
import { EMPTY_SUBJECT, subjectSchema, toSubjectInput, type SubjectFormValues } from './schemas'

interface Props {
  subject?: Subject
  onClose: () => void
}

/** Create and edit dialog of a subject. */
export function SubjectDialog({ subject, onClose }: Props) {
  const { t } = useTranslation(['dean', 'errors'])
  const create = subjectsApi.useCreate()
  const update = subjectsApi.useUpdate(subject?.id ?? '')
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<SubjectFormValues>({
    resolver: zodResolver(subjectSchema),
    defaultValues: subject
      ? { code: subject.code, name: subject.name, credits: String(subject.credits) }
      : EMPTY_SUBJECT,
  })
  const err = (name: keyof SubjectFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) => {
    const mutation = subject ? update : create
    mutation.mutate(toSubjectInput(values), {
      onSuccess: () => {
        toast.success(t(subject ? 'dean:structure.saved' : 'dean:structure.created'))
        onClose()
      },
      onError: (e) => {
        const shown = applyFieldErrors(
          e,
          (path) => path in values,
          (path, code) => setError(path as keyof SubjectFormValues, { message: code }),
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
              subject
                ? 'dean:structure.subjects.dialog.titleEdit'
                : 'dean:structure.subjects.dialog.titleNew',
            )}
          </DialogTitle>
        </DialogHeader>
        <form id="subject-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <TextField
            label={t('dean:structure.subjects.dialog.code')}
            required
            error={err('code')}
            {...register('code')}
          />
          <TextField
            label={t('dean:structure.subjects.dialog.name')}
            required
            error={err('name')}
            {...register('name')}
          />
          <TextField
            label={t('dean:structure.subjects.dialog.credits')}
            hint={t('dean:structure.subjects.dialog.creditsHint')}
            inputMode="numeric"
            required
            error={err('credits')}
            {...register('credits')}
          />
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dean:structure.cancel')}
          </Button>
          <Button type="submit" form="subject-form" loading={create.isPending || update.isPending}>
            {t(subject ? 'dean:structure.save' : 'dean:structure.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
