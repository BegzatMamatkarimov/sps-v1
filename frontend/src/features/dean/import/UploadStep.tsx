import { UploadIcon } from 'lucide-react'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { ApiError } from '@/api/client'
import type { ImportKind } from '@/api/import.types'
import { Button } from '@/components/ui/button'
import { errorText } from '@/lib/errors'
import { StepHeading } from './StepHeading'

const FILE_CODES = ['invalid', 'required', 'too_long', 'too_many_rows']

interface Props {
  kind: ImportKind
  pending: boolean
  error: unknown
  onFile: (file: File) => void
  onBack: () => void
}

/** Step 2: choose the .xlsx; it is checked on the server right away (dry run). */
export function UploadStep({ kind, pending, error, onFile, onBack }: Props) {
  const { t } = useTranslation('dean')
  const input = useRef<HTMLInputElement>(null)
  const fileCode = error instanceof ApiError ? error.fields.file : undefined
  const message = !error
    ? null
    : fileCode
      ? t(`import.fileErrors.${FILE_CODES.includes(fileCode) ? fileCode : 'invalid'}`)
      : errorText(t, error)

  return (
    <section className="flex flex-col gap-4" aria-labelledby="import-upload">
      <StepHeading id="import-upload">
        {t('import.upload.title', { kind: t(`import.kinds.${kind}`) })}
      </StepHeading>
      <p className="text-caption">{t('import.upload.limits')}</p>
      {/* The input is driven by the button below, so keyboard users get a real, focusable control. */}
      <input
        ref={input}
        type="file"
        hidden
        tabIndex={-1}
        aria-hidden
        accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
        onChange={(e) => {
          const file = e.target.files?.[0]
          e.target.value = '' // the same file can be chosen again after a fix
          if (file) onFile(file)
        }}
      />
      {message && (
        <p role="alert" className="text-destructive text-sm">
          {message}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" onClick={onBack} disabled={pending}>
          {t('import.back')}
        </Button>
        <Button onClick={() => input.current?.click()} disabled={pending}>
          <UploadIcon aria-hidden />
          {pending ? t('import.upload.checking') : t('import.upload.choose')}
        </Button>
      </div>
    </section>
  )
}
