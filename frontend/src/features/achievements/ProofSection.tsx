import { useState } from 'react'
import { Controller, type Control } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import type { FileRef } from '@/api/achievements.types'
import { useEvents } from '@/api/events'
import type { EventItem } from '@/api/events.types'
import { FileDropzone } from '@/components/FileDropzone'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Field, FieldLabel } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { AchievementFormValues } from './achievementSchema'

const NONE = 'none'

interface Props {
  control: Control<AchievementFormValues>
  initialFile: FileRef | null
  /** Called when the student picks a catalog event: the form prefills empty fields from it. */
  onEvent: (event: EventItem | undefined) => void
  onUploadingChange: (uploading: boolean) => void
}

/** The proof file and the optional link to a catalog event. */
export function ProofSection({ control, initialFile, onEvent, onUploadingChange }: Props) {
  const { t } = useTranslation('achievements')
  const events = useEvents({ when: 'all' })
  const [file, setFile] = useState<FileRef | null>(initialFile)
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('form.sections.proof')}</h2>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <Controller
          control={control}
          name="fileId"
          render={({ field }) => (
            <Field>
              <FieldLabel>{t('form.fields.file')}</FieldLabel>
              <FileDropzone
                label={t('form.fields.chooseFile')}
                value={file}
                onUploadingChange={onUploadingChange}
                onChange={(f) => {
                  setFile(f)
                  field.onChange(f?.id ?? '')
                }}
              />
            </Field>
          )}
        />
        <Controller
          control={control}
          name="eventId"
          render={({ field }) => (
            <Field>
              <FieldLabel htmlFor="event-select">{t('form.fields.event')}</FieldLabel>
              <Select
                value={field.value || NONE}
                onValueChange={(v) => {
                  field.onChange(v === NONE ? '' : v)
                  onEvent(events.data?.find((e) => e.id === v))
                }}
              >
                <SelectTrigger id="event-select" className="w-full">
                  <SelectValue placeholder={t('form.fields.eventPlaceholder')} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NONE}>{t('form.fields.eventNone')}</SelectItem>
                  {events.data?.map((e) => (
                    <SelectItem key={e.id} value={e.id}>
                      {e.title}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
        />
      </CardContent>
    </Card>
  )
}
