import { useTranslation } from 'react-i18next'
import type { ImportResult } from '@/api/import.types'
import { StatCard } from '@/components/StatCard'
import { formatDecimal } from '@/lib/format'
import { Button } from '@/components/ui/button'
import { ErrorsTable } from './ErrorsTable'
import { StepHeading } from './StepHeading'

interface Props {
  result: ImportResult
  fileName: string
  committing: boolean
  onCommit: () => void
  onAnother: () => void
}

/** Step 3: what the file would do; the commit is disabled while any row has an error. */
export function PreviewStep({ result, fileName, committing, onCommit, onAnother }: Props) {
  const { t } = useTranslation('dean')
  const blocked = result.errors.length > 0
  const empty = result.rows === 0
  return (
    <section className="flex flex-col gap-4" aria-labelledby="import-preview">
      <StepHeading id="import-preview">{t('import.preview.title', { file: fileName })}</StepHeading>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
        <StatCard label={t('import.counts.rows')} value={formatDecimal(result.rows, 0)} />
        <StatCard label={t('import.counts.created')} value={formatDecimal(result.created, 0)} />
        <StatCard label={t('import.counts.updated')} value={formatDecimal(result.updated, 0)} />
        <StatCard label={t('import.counts.unchanged')} value={formatDecimal(result.unchanged, 0)} />
      </div>
      {blocked ? (
        <>
          <p role="alert" className="text-destructive text-sm">
            {t('import.preview.errors', { count: result.errors.length })}
          </p>
          <ErrorsTable errors={result.errors} />
        </>
      ) : (
        <p className="text-caption">{empty ? t('import.preview.empty') : t('import.preview.ok')}</p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" onClick={onAnother} disabled={committing}>
          {t('import.preview.another')}
        </Button>
        <Button onClick={onCommit} disabled={blocked || empty || committing}>
          {committing ? t('import.preview.committing') : t('import.preview.commit')}
        </Button>
      </div>
    </section>
  )
}
