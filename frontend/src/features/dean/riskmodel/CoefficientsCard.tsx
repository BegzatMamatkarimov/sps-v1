import { useTranslation } from 'react-i18next'
import type { RiskModel } from '@/api/riskModel.types'
import { formatSigned } from '@/lib/format'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

/** Weights of the standardized features: right (red) raises the risk, left (green) lowers it. */
export function CoefficientsCard({ model }: { model: RiskModel }) {
  const { t } = useTranslation('dean')
  const rows = [...model.coefficients].sort((a, b) => Math.abs(b.weight) - Math.abs(a.weight))
  const max = Math.max(...rows.map((r) => Math.abs(r.weight)), 1e-9)
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('riskModel.coefficients.title')}</h2>
        <p className="text-caption">{t('riskModel.coefficients.hint')}</p>
      </CardHeader>
      <CardContent>
        <ul className="flex flex-col gap-2">
          {rows.map((r) => {
            const up = r.weight > 0
            const name = t(`riskModel.features.${r.feature}`, { defaultValue: r.feature })
            const direction = t(
              up ? 'riskModel.coefficients.raises' : 'riskModel.coefficients.lowers',
            )
            return (
              <li key={r.feature} className="grid grid-cols-[9rem_1fr_4rem] items-center gap-3">
                <span className="truncate text-sm">{name}</span>
                <div className="bg-muted relative h-3 rounded-full" aria-hidden>
                  <span className="bg-border absolute top-0 left-1/2 h-3 w-px" />
                  <span
                    className={`absolute top-0 h-3 rounded-full ${up ? 'bg-danger left-1/2' : 'bg-success right-1/2'}`}
                    style={{ width: `${(Math.abs(r.weight) / max) * 50}%` }}
                  />
                </div>
                <span className="text-right text-sm tabular-nums">
                  {formatSigned(r.weight)}
                  <span className="sr-only"> {direction}</span>
                </span>
              </li>
            )
          })}
        </ul>
      </CardContent>
    </Card>
  )
}
