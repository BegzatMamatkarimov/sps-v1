import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { EmptyState } from '@/components/EmptyState'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

interface Props {
  title: string
  /** What one bar counts, for the tooltip and the accessible label. */
  series: string
  data: { label: string; value: number }[]
  empty: string
}

/** A card with one bar chart (docs/design-system.md#charts: 4px radius on top, no legend for one series). */
export function BarCard({ title, series, data, empty }: Props) {
  const isEmpty = data.every((d) => d.value === 0)
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{title}</h2>
      </CardHeader>
      <CardContent>
        {isEmpty ? (
          <EmptyState title={empty} />
        ) : (
          <div
            role="img"
            aria-label={`${title}: ${data.map((d) => `${d.label} ${d.value}`).join(', ')}`}
            className="h-60 w-full"
          >
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data} margin={{ top: 8, right: 8, bottom: 0, left: -16 }}>
                <CartesianGrid stroke="hsl(var(--border))" vertical={false} />
                <XAxis
                  dataKey="label"
                  tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 12 }}
                  stroke="hsl(var(--border))"
                />
                <YAxis
                  allowDecimals={false}
                  tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 12 }}
                  stroke="hsl(var(--border))"
                />
                <Tooltip
                  cursor={{ fill: 'hsl(var(--muted))' }}
                  contentStyle={{
                    background: 'hsl(var(--surface))',
                    border: '1px solid hsl(var(--border))',
                    borderRadius: 8,
                  }}
                  labelStyle={{ color: 'hsl(var(--foreground))' }}
                />
                <Bar
                  dataKey="value"
                  name={series}
                  fill="hsl(var(--chart-1))"
                  radius={[4, 4, 0, 0]}
                  isAnimationActive={false}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
