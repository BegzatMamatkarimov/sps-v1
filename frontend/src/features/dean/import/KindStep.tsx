import { DownloadIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { importTemplateUrl } from '@/api/import'
import { IMPORT_KINDS, type ImportKind } from '@/api/import.types'
import { SegmentedControl } from '@/components/SegmentedControl'
import { Button } from '@/components/ui/button'
import { StepHeading } from './StepHeading'

interface Props {
  kind: ImportKind
  onKind: (kind: ImportKind) => void
  onNext: () => void
}

/** Step 1: what to import, with the template to start from. */
export function KindStep({ kind, onKind, onNext }: Props) {
  const { t } = useTranslation('dean')
  return (
    <section className="flex flex-col gap-4" aria-labelledby="import-kind">
      <StepHeading id="import-kind">{t('import.kind.title')}</StepHeading>
      <SegmentedControl
        label={t('import.kind.label')}
        value={kind}
        onChange={onKind}
        options={IMPORT_KINDS.map((k) => ({ value: k, label: t(`import.kinds.${k}`) }))}
      />
      <p className="text-caption">{t(`import.hints.${kind}`)}</p>
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" asChild>
          <a href={importTemplateUrl(kind)} download>
            <DownloadIcon aria-hidden />
            {t('import.template')}
          </a>
        </Button>
        <Button onClick={onNext}>{t('import.next')}</Button>
      </div>
    </section>
  )
}
