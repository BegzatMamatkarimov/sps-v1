import { useTranslation } from 'react-i18next'
import {
  CartesianGrid,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import type { RiskModel } from '@/api/riskModel.types'
import { formatDecimal } from '@/lib/format'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

const AXIS = { fill: 'hsl(var(--muted-foreground))', fontSize: 12 }

/** ROC curves of both methods; the diagonal is a coin toss. */
export function RocCard({ model }: { model: RiskModel }) {
  const { t } = useTranslation('dean')
  const label = t('riskModel.roc.label', {
    ml: formatDecimal(model.metrics.ml.auc, 3),
    rules: formatDecimal(model.metrics.rules.auc, 3),
  })
  // one row per fpr of the ML curve; the rules' tpr is read at the nearest point
  const data = model.metrics.ml.roc.map((p) => ({
    fpr: p.fpr,
    ml: p.tpr,
    rules: nearest(model.metrics.rules.roc, p.fpr),
  }))
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('riskModel.roc.title')}</h2>
      </CardHeader>
      <CardContent>
        <div role="img" aria-label={label} className="h-72 w-full">
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={data} margin={{ top: 8, right: 12, bottom: 16, left: -8 }}>
              <CartesianGrid stroke="hsl(var(--border))" />
              <XAxis
                dataKey="fpr"
                type="number"
                domain={[0, 1]}
                tick={AXIS}
                stroke="hsl(var(--border))"
                label={{
                  value: t('riskModel.roc.x'),
                  position: 'insideBottom',
                  offset: -8,
                  ...AXIS,
                }}
              />
              <YAxis domain={[0, 1]} tick={AXIS} stroke="hsl(var(--border))" />
              <ReferenceLine
                segment={[
                  { x: 0, y: 0 },
                  { x: 1, y: 1 },
                ]}
                stroke="hsl(var(--border))"
                strokeDasharray="4 4"
              />
              <Tooltip
                contentStyle={{
                  background: 'hsl(var(--surface))',
                  border: '1px solid hsl(var(--border))',
                  borderRadius: 8,
                }}
              />
              <Line
                dataKey="ml"
                name={t('riskModel.cards.ml')}
                stroke="hsl(var(--chart-1))"
                strokeWidth={2}
                dot={false}
                isAnimationActive={false}
              />
              <Line
                dataKey="rules"
                name={t('riskModel.cards.rules')}
                stroke="hsl(var(--chart-4))"
                strokeWidth={2}
                strokeDasharray="6 3"
                dot={false}
                isAnimationActive={false}
              />
            </LineChart>
          </ResponsiveContainer>
        </div>
        <ul className="text-caption mt-2 flex gap-4">
          <li>— {t('riskModel.cards.ml')}</li>
          <li>- - {t('riskModel.cards.rules')}</li>
        </ul>
      </CardContent>
    </Card>
  )
}

function nearest(curve: { fpr: number; tpr: number }[], fpr: number): number {
  let best = curve[0]
  for (const p of curve) if (Math.abs(p.fpr - fpr) < Math.abs((best?.fpr ?? 0) - fpr)) best = p
  return best?.tpr ?? 0
}
