import { useTranslation } from 'react-i18next'
import type { ModelMetrics, RiskModel } from '@/api/riskModel.types'
import { formatDecimal } from '@/lib/format'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

const num = (v: number | undefined) => formatDecimal(v, 3)

function MetricsCard({ kind, m }: { kind: 'ml' | 'rules'; m: ModelMetrics }) {
  const { t } = useTranslation('dean')
  const rows: [string, string][] = [
    ['auc', `${num(m.auc)} (${num(m.aucCi.low)}–${num(m.aucCi.high)})`],
    ['prAuc', num(m.prAuc)],
    ['f1', num(m.f1)],
    ['precision', num(m.precision)],
    ['recall', num(m.recall)],
    ['brier', num(m.brier)],
  ]
  return (
    <Card data-testid={`metrics-${kind}`}>
      <CardHeader>
        <h2 className="text-section-title">{t(`riskModel.cards.${kind}`)}</h2>
        <p className="text-caption">
          {t('riskModel.cards.sample', { n: m.n, positives: m.positives })}
        </p>
      </CardHeader>
      <CardContent>
        <dl className="grid grid-cols-2 gap-x-4 gap-y-2 sm:grid-cols-3">
          {rows.map(([key, value]) => (
            <div key={key}>
              <dt className="text-caption">{t(`riskModel.metrics.${key}`)}</dt>
              <dd className="text-lg font-semibold tabular-nums">{value}</dd>
            </div>
          ))}
        </dl>
      </CardContent>
    </Card>
  )
}

/** ML and the rules side by side on the same independent test cohort. */
export function MetricCards({ model }: { model: RiskModel }) {
  return (
    <div className="grid gap-4 md:grid-cols-2">
      <MetricsCard kind="ml" m={model.metrics.ml} />
      <MetricsCard kind="rules" m={model.metrics.rules} />
    </div>
  )
}
