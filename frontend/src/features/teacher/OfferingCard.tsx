import { AlertTriangleIcon } from 'lucide-react'
import { Link } from 'react-router'
import { useTranslation } from 'react-i18next'
import type { OfferingSummary } from '@/api/teacher.types'
import { Badge } from '@/components/ui/badge'
import { DASH, formatScore } from '@/lib/format'

/** A subject card of the dashboard; the whole card leads to the offering page. */
export function OfferingCard({ offering: o }: { offering: OfferingSummary }) {
  const { t } = useTranslation('teacher')
  return (
    <Link
      to={`/teacher/offerings/${o.id}`}
      aria-labelledby={`offering-${o.id} offering-${o.id}-group`}
      className="bg-surface shadow-elevation-1 hover:bg-muted flex flex-col gap-2 rounded-lg border p-5 transition-colors"
    >
      <div className="flex items-start justify-between gap-2">
        <h3 id={`offering-${o.id}`} className="text-section-title">
          {o.subject.name}
        </h3>
        {o.atRiskCount > 0 && (
          <Badge variant="warning">
            <AlertTriangleIcon aria-hidden /> {t('card.atRisk', { count: o.atRiskCount })}
          </Badge>
        )}
      </div>
      <div id={`offering-${o.id}-group`} className="text-caption">
        {o.groupName}
      </div>
      <div className="text-caption flex flex-wrap gap-x-4">
        <span>{t('card.students', { count: o.studentCount })}</span>
        <span>
          {t('card.avg', { value: o.avgTotal === undefined ? DASH : formatScore(o.avgTotal) })}
        </span>
      </div>
    </Link>
  )
}
