import { OctagonAlertIcon, TriangleAlertIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Risk } from '@/api/student.types'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { reasonText } from '@/lib/riskReasons'

/** Shown only for MEDIUM and HIGH: the level, the reasons in plain words and a way to ask the assistant. */
export function RiskBanner({ risk }: { risk: Risk }) {
  const { t } = useTranslation('student')
  if (risk.level === 'LOW') return null
  const high = risk.level === 'HIGH'
  const Icon = high ? OctagonAlertIcon : TriangleAlertIcon
  return (
    <section
      aria-label={t('risk.banner', { level: t(`risk.levels.${risk.level}`) })}
      className={cn(
        'flex flex-col gap-4 rounded-lg border p-5 sm:flex-row sm:items-start',
        high ? 'bg-danger/12 border-danger/30' : 'bg-warning/12 border-warning/30',
      )}
    >
      <Icon
        className={cn('mt-0.5 size-5 shrink-0', high ? 'text-danger' : 'text-warning')}
        aria-hidden
      />
      <div className="min-w-0 flex-1">
        <h2 className="text-section-title">
          {t('risk.banner', { level: t(`risk.levels.${risk.level}`) })}
        </h2>
        <ul className="mt-2 list-disc pl-5">
          {risk.reasons.map((code) => (
            <li key={code}>{reasonText(t, code)}</li>
          ))}
        </ul>
      </div>
      <Button asChild variant="secondary" className="shrink-0">
        <Link to={`/assistant?q=${encodeURIComponent(t('risk.question'))}`}>{t('risk.ask')}</Link>
      </Button>
    </section>
  )
}
