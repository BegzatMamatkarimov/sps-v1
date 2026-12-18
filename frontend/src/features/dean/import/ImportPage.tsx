import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useImportRun } from '@/api/import'
import type { ImportKind, ImportResult } from '@/api/import.types'
import { PageHeader } from '@/components/PageHeader'
import { errorText } from '@/lib/errors'
import { ImportStepper } from './ImportStepper'
import { KindStep } from './KindStep'
import { PreviewStep } from './PreviewStep'
import { ResultStep } from './ResultStep'
import { type ImportStep } from './steps'
import { UploadStep } from './UploadStep'

/** `/dean/import`: Excel import of students, grades and attendance (docs/screens.md#dean-import). */
export function DeanImportPage() {
  const { t } = useTranslation('dean')
  const [step, setStep] = useState<ImportStep>('kind')
  const [kind, setKind] = useState<ImportKind>('students')
  const [file, setFile] = useState<File | null>(null)
  const [preview, setPreview] = useState<ImportResult | null>(null)
  const [done, setDone] = useState<ImportResult | null>(null)
  const run = useImportRun(kind)
  // A response that arrives after the user went back (or restarted) belongs to a step that is gone.
  const attempt = useRef(0)

  function go(next: ImportStep) {
    attempt.current += 1
    run.reset()
    setStep(next)
  }

  function check(f: File) {
    setFile(f)
    const mine = ++attempt.current
    run.mutate(
      { file: f, dryRun: true },
      {
        onSuccess: (r) => {
          if (attempt.current !== mine) return
          setPreview(r)
          setStep('preview')
        },
      },
    )
  }

  function commit() {
    if (!file) return
    run.mutate(
      { file, dryRun: false },
      {
        onSuccess: (r) => {
          if (r.errors.length > 0) return setPreview(r) // changed since the check: nothing was written
          setDone(r)
          setPreview(null)
          setStep('result')
        },
        onError: (e) => toast.error(errorText(t, e)),
      },
    )
  }

  function restart() {
    setFile(null)
    setPreview(null)
    setDone(null)
    go('kind')
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('import.title')} description={t('import.description')} />
      <ImportStepper step={step} />
      {step === 'kind' && <KindStep kind={kind} onKind={setKind} onNext={() => go('upload')} />}
      {step === 'upload' && (
        <UploadStep
          kind={kind}
          pending={run.isPending}
          error={run.error}
          onFile={check}
          onBack={() => go('kind')}
        />
      )}
      {step === 'preview' && preview && file && (
        <PreviewStep
          result={preview}
          fileName={file.name}
          committing={run.isPending}
          onCommit={commit}
          onAnother={() => {
            setPreview(null)
            go('upload')
          }}
        />
      )}
      {step === 'result' && done && <ResultStep result={done} onRestart={restart} />}
    </div>
  )
}
