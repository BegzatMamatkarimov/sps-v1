import { useTranslation } from 'react-i18next'
import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import type { GpaTrendResponse } from '@/api/student.types'
import { formatGpa } from '@/lib/format'

/** Line chart of the GPA of every completed semester (dashboard card and staff student page). */
export function GpaTrendChart({ items }: { items: GpaTrendResponse['items'] }) {
  const { t } = useTranslation('student')
  return (
    <div
      role="img"
      aria-label={`${t('trend.chartLabel')}: ${items.map((p) => `${p.name} ${formatGpa(p.gpa)}`).join(', ')}`}
      className="h-60 w-full"
    >
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={items} margin={{ top: 8, right: 16, bottom: 0, left: -16 }}>
          <CartesianGrid stroke="hsl(var(--border))" vertical={false} />
          <XAxis
            dataKey="name"
            tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 12 }}
            stroke="hsl(var(--border))"
          />
          <YAxis
            domain={[0, 4]}
            ticks={[0, 1, 2, 3, 4]}
            tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 12 }}
            stroke="hsl(var(--border))"
          />
          <Tooltip
            formatter={(v) => formatGpa(Number(v))}
            contentStyle={{
              background: 'hsl(var(--surface))',
              border: '1px solid hsl(var(--border))',
              borderRadius: 8,
            }}
            labelStyle={{ color: 'hsl(var(--foreground))' }}
          />
          <Line
            type="monotone"
            dataKey="gpa"
            name={t('trend.series')}
            stroke="hsl(var(--chart-1))"
            strokeWidth={2}
            dot={{ r: 4 }}
            isAnimationActive={false}
          />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}
