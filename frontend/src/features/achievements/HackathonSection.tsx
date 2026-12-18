import { Controller, type Control, type FieldErrors, type UseFormRegister } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { TagInput } from '@/components/TagInput'
import { TextField } from '@/components/TextField'
import { Textarea } from '@/components/ui/textarea'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { fieldErrorText } from '@/lib/errors'
import type { AchievementFormValues } from './achievementSchema'

interface Props {
  control: Control<AchievementFormValues>
  register: UseFormRegister<AchievementFormValues>
  errors: FieldErrors<AchievementFormValues>
}

/** Team and project details: shown only for the type Hackathon. */
export function HackathonSection({ control, register, errors }: Props) {
  const { t } = useTranslation('achievements')
  const err = (name: keyof AchievementFormValues['hackathon']) => {
    const code = errors.hackathon?.[name]?.message
    return typeof code === 'string' ? fieldErrorText(t, code) : undefined
  }
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('form.sections.hackathon')}</h2>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <TextField
          label={t('form.fields.teamName')}
          required
          error={err('teamName')}
          {...register('hackathon.teamName')}
        />
        <Field data-invalid={err('teamMembers') ? true : undefined}>
          <FieldLabel htmlFor="team-members">
            {t('form.fields.teamMembers')}
            <span aria-hidden className="text-danger">
              {' '}
              *
            </span>
          </FieldLabel>
          <Controller
            control={control}
            name="hackathon.teamMembers"
            render={({ field }) => (
              <TagInput
                label={t('form.fields.teamMembers')}
                placeholder={t('form.fields.teamMembersHint')}
                value={field.value}
                onChange={field.onChange}
                max={20}
                id="team-members"
                invalid={!!err('teamMembers')}
              />
            )}
          />
          {err('teamMembers') && <FieldError>{err('teamMembers')}</FieldError>}
        </Field>
        <TextField
          label={t('form.fields.projectName')}
          required
          error={err('projectName')}
          {...register('hackathon.projectName')}
        />
        <Field data-invalid={err('projectDescription') ? true : undefined}>
          <FieldLabel htmlFor="project-description">
            {t('form.fields.projectDescription')}
          </FieldLabel>
          <Textarea
            id="project-description"
            rows={3}
            {...register('hackathon.projectDescription')}
          />
          {err('projectDescription') && <FieldError>{err('projectDescription')}</FieldError>}
        </Field>
        <TextField
          label={t('form.fields.githubUrl')}
          hint={t('form.fields.githubHint')}
          inputMode="url"
          error={err('githubUrl')}
          {...register('hackathon.githubUrl')}
        />
        <TextField
          label={t('form.fields.demoUrl')}
          inputMode="url"
          error={err('demoUrl')}
          {...register('hackathon.demoUrl')}
        />
      </CardContent>
    </Card>
  )
}
