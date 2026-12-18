import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, type Control } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useAdminUsers } from '@/api/adminUsers'
import { useDeanGroups } from '@/api/dean'
import { useSemesters } from '@/api/student'
import { offeringsApi, useDeanSubjects } from '@/api/structure'
import type { StructOffering } from '@/api/structure.types'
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
import { EMPTY_OFFERING, offeringSchema, toOfferingInput, type OfferingFormValues } from './schemas'

interface Choice {
  id: string
  label: string
}

interface PickerProps {
  control: Control<OfferingFormValues>
  name: keyof OfferingFormValues
  label: string
  choices: Choice[]
  error?: string
}

function Picker({ control, name, label, choices, error }: PickerProps) {
  const { t } = useTranslation('dean')
  return (
    <Controller
      control={control}
      name={name}
      render={({ field }) => (
        <Field data-invalid={error ? true : undefined}>
          <FieldLabel htmlFor={`offering-${name}`}>
            {label}
            <span aria-hidden className="text-danger">
              {' '}
              *
            </span>
          </FieldLabel>
          <Select value={field.value} onValueChange={field.onChange}>
            <SelectTrigger id={`offering-${name}`} className="w-full">
              <SelectValue placeholder={t('structure.offerings.dialog.choose')} />
            </SelectTrigger>
            <SelectContent>
              {choices.map((c) => (
                <SelectItem key={c.id} value={c.id}>
                  {c.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {error && <FieldError>{error}</FieldError>}
        </Field>
      )}
    />
  )
}

interface Props {
  offering?: StructOffering
  onClose: () => void
}

/** Create and edit dialog of an offering: a subject taught to a group by a teacher in a semester. */
export function OfferingDialog({ offering, onClose }: Props) {
  const { t } = useTranslation(['dean', 'errors'])
  const subjects = useDeanSubjects()
  const groups = useDeanGroups()
  const semesters = useSemesters()
  const teachers = useAdminUsers({ role: 'TEACHER', isActive: true, page: 1, limit: 100 })
  const teacherList = (teachers.data?.items ?? []).map((u) => ({ id: u.id, label: u.fullName }))
  // The current teacher stays selectable even when the account was deactivated since.
  const teacherChoices =
    offering && !teacherList.some((u) => u.id === offering.teacher.id)
      ? [{ id: offering.teacher.id, label: offering.teacher.name }, ...teacherList]
      : teacherList
  const create = offeringsApi.useCreate()
  const update = offeringsApi.useUpdate(offering?.id ?? '')
  const {
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<OfferingFormValues>({
    resolver: zodResolver(offeringSchema),
    defaultValues: offering
      ? {
          subjectId: offering.subject.id,
          groupId: offering.group.id,
          teacherId: offering.teacher.id,
          semesterId: offering.semester.id,
        }
      : EMPTY_OFFERING,
  })
  const err = (name: keyof OfferingFormValues) => {
    const code = errors[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }

  const submit = handleSubmit((values) => {
    const mutation = offering ? update : create
    mutation.mutate(toOfferingInput(values), {
      onSuccess: () => {
        toast.success(t(offering ? 'dean:structure.saved' : 'dean:structure.created'))
        onClose()
      },
      onError: (e) => {
        const shown = applyFieldErrors(
          e,
          (path) => path in values,
          (path, code) => setError(path as keyof OfferingFormValues, { message: code }),
        )
        if (!shown) toast.error(errorText(t, e))
      },
    })
  })

  const d = (key: string) => t(`dean:structure.offerings.dialog.${key}`)
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-[480px]">
        <DialogHeader>
          <DialogTitle>{d(offering ? 'titleEdit' : 'titleNew')}</DialogTitle>
        </DialogHeader>
        <form id="offering-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
          <Picker
            control={control}
            name="subjectId"
            label={d('subject')}
            error={err('subjectId')}
            choices={(subjects.data ?? []).map((s) => ({
              id: s.id,
              label: `${s.code} · ${s.name}`,
            }))}
          />
          <Picker
            control={control}
            name="groupId"
            label={d('group')}
            error={err('groupId')}
            choices={(groups.data ?? []).map((g) => ({ id: g.id, label: g.name }))}
          />
          <Picker
            control={control}
            name="teacherId"
            label={d('teacher')}
            error={err('teacherId')}
            choices={teacherChoices}
          />
          <Picker
            control={control}
            name="semesterId"
            label={d('semester')}
            error={err('semesterId')}
            choices={(semesters.data ?? []).map((s) => ({ id: s.id, label: s.name }))}
          />
        </form>
        <DialogFooter>
          <Button variant="secondary" onClick={onClose}>
            {t('dean:structure.cancel')}
          </Button>
          <Button type="submit" form="offering-form" loading={create.isPending || update.isPending}>
            {t(offering ? 'dean:structure.save' : 'dean:structure.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
