import { FileIcon, UploadIcon, XIcon } from 'lucide-react'
import { useEffect, useRef, useState, type DragEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { FileRef } from '@/api/achievements.types'
import { useUpload } from '@/api/uploads'
import { ProgressBar } from '@/components/ProgressBar'
import { Button } from '@/components/ui/button'
import { errorText, fieldErrorText } from '@/lib/errors'
import { ApiError } from '@/api/client'

const ACCEPT = ['application/pdf', 'image/png', 'image/jpeg']
const MAX_BYTES = 5 * 1024 * 1024

interface FileDropzoneProps {
  value: FileRef | null
  onChange: (file: FileRef | null) => void
  label: string
  /** Lets a form keep its submit button disabled while a file is on its way. */
  onUploadingChange?: (uploading: boolean) => void
}

/** Drop or choose a PDF/PNG/JPG up to 5 MB; shows upload progress, then the name with a remove button. */
export function FileDropzone({ value, onChange, label, onUploadingChange }: FileDropzoneProps) {
  const { t } = useTranslation()
  const { upload, progress, error, uploading, clearError } = useUpload()
  const [localError, setLocalError] = useState<string | null>(null)
  const [dragging, setDragging] = useState(false)
  const input = useRef<HTMLInputElement>(null)
  useEffect(() => onUploadingChange?.(uploading), [uploading, onUploadingChange])

  async function handle(file: File | undefined) {
    if (!file) return
    clearError()
    if (!ACCEPT.includes(file.type)) return setLocalError(fieldErrorText(t, 'invalid'))
    if (file.size > MAX_BYTES) return setLocalError(fieldErrorText(t, 'too_long'))
    setLocalError(null)
    const stored = await upload(file)
    if (stored) onChange(stored)
  }

  function onDrop(e: DragEvent) {
    e.preventDefault()
    setDragging(false)
    void handle(e.dataTransfer.files[0])
  }

  const serverError =
    error instanceof ApiError && error.fields.file
      ? fieldErrorText(t, error.fields.file)
      : error
        ? errorText(t, error)
        : null
  const message = localError ?? serverError

  if (value) {
    return (
      <div className="flex items-center gap-3 rounded-md border px-3 py-2">
        <FileIcon className="text-muted-foreground size-4 shrink-0" aria-hidden />
        <span className="min-w-0 flex-1 truncate">{value.name}</span>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          icon={<XIcon />}
          onClick={() => onChange(null)}
        >
          {t('common:removeFile')}
        </Button>
      </div>
    )
  }
  return (
    <div className="flex flex-col gap-2">
      <div
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={onDrop}
        className={`flex flex-col items-center gap-2 rounded-md border border-dashed px-4 py-6 text-center ${dragging ? 'bg-muted' : ''}`}
      >
        <UploadIcon className="text-muted-foreground size-6" aria-hidden />
        <p className="text-caption">{t('common:dropzoneHint')}</p>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          disabled={uploading}
          onClick={() => input.current?.click()}
        >
          {label}
        </Button>
        <input
          ref={input}
          type="file"
          accept=".pdf,.png,.jpg,.jpeg,application/pdf,image/png,image/jpeg"
          className="sr-only"
          aria-label={label}
          tabIndex={-1}
          data-testid="file-input"
          onChange={(e) => {
            void handle(e.target.files?.[0])
            e.target.value = ''
          }}
        />
      </div>
      {progress !== null && <ProgressBar value={progress} label={t('common:uploading')} />}
      {message && (
        <p role="alert" className="text-danger text-sm">
          {message}
        </p>
      )}
    </div>
  )
}
