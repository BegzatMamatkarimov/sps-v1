import { DownloadIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ImportCredential, ImportResult } from '@/api/import.types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { DataTable, type Column } from '@/components/DataTable'
import { Button } from '@/components/ui/button'
import { credentialsCsv, downloadText } from './csv'
import { StepHeading } from './StepHeading'

interface Props {
  result: ImportResult
  onRestart: () => void
}

/** Step 4: what was written, and the one-time passwords of the new accounts. */
export function ResultStep({ result, onRestart }: Props) {
  const { t } = useTranslation('dean')
  const credentials = result.credentials ?? []
  const [saved, setSaved] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const unsaved = credentials.length > 0 && !saved

  // The passwords exist only here: leaving or reloading before the CSV is saved loses them for good.
  useEffect(() => {
    if (!unsaved) return
    const warn = (e: BeforeUnloadEvent) => e.preventDefault()
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [unsaved])

  const columns: Column<ImportCredential>[] = [
    { key: 'email', header: t('import.credentials.email'), cell: (c) => c.email },
    { key: 'name', header: t('import.credentials.name'), cell: (c) => c.fullName },
    {
      key: 'password',
      header: t('import.credentials.password'),
      cell: (c) => <code>{c.password}</code>,
    },
  ]
  function download() {
    downloadText(
      'credentials.csv',
      credentialsCsv(credentials, [
        t('import.credentials.email'),
        t('import.credentials.name'),
        t('import.credentials.password'),
      ]),
    )
    setSaved(true)
  }
  return (
    <section className="flex flex-col gap-4" aria-labelledby="import-result">
      <StepHeading id="import-result">{t('import.result.title')}</StepHeading>
      <p role="status">
        {t('import.result.summary', {
          created: result.created,
          updated: result.updated,
          unchanged: result.unchanged,
        })}
      </p>
      {credentials.length > 0 && (
        <>
          <p className="text-caption">{t('import.credentials.once')}</p>
          <DataTable
            columns={columns}
            rows={credentials}
            getRowId={(c) => c.email}
            pageSize={10}
            density="compact"
          />
          <div>
            <Button variant="secondary" onClick={download}>
              <DownloadIcon aria-hidden />
              {t('import.credentials.download')}
            </Button>
          </div>
        </>
      )}
      <div>
        <Button onClick={() => (unsaved ? setConfirming(true) : onRestart())}>
          {t('import.result.again')}
        </Button>
      </div>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t('import.credentials.leaveTitle')}
        description={t('import.credentials.leaveText')}
        confirmLabel={t('import.credentials.leaveConfirm')}
        destructive
        onConfirm={onRestart}
      />
    </section>
  )
}
