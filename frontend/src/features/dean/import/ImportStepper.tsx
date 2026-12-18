import { useTranslation } from 'react-i18next'
import { cn } from '@/lib/utils'

import { IMPORT_STEPS, type ImportStep } from './steps'

/** The four stages as an ordered list; the current one is marked for screen readers. */
export function ImportStepper({ step }: { step: ImportStep }) {
  const { t } = useTranslation('dean')
  const current = IMPORT_STEPS.indexOf(step)
  return (
    <ol className="flex flex-wrap gap-2" aria-label={t('import.stepsLabel')}>
      {IMPORT_STEPS.map((s, i) => (
        <li
          key={s}
          aria-current={i === current ? 'step' : undefined}
          className={cn(
            'flex items-center gap-2 rounded-full border px-3 py-1 text-sm',
            i === current && 'border-primary text-foreground font-medium',
            i < current && 'text-muted-foreground',
            i > current && 'text-muted-foreground',
          )}
        >
          <span className="text-caption tabular-nums">{i + 1}</span>
          {t(`import.steps.${s}`)}
        </li>
      ))}
    </ol>
  )
}
