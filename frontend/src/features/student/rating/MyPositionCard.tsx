import { useTranslation } from 'react-i18next'
import type { RatingResponse } from '@/api/student.types'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { formatGpa } from '@/lib/format'

/** Place, score and the gap to the next place (the nearest better score above). */
export function MyPositionCard({ data }: { data: RatingResponse }) {
  const { t } = useTranslation('student')
  const { me, items } = data
  // the closest score above mine, whatever the order of the rows
  const above = items.filter((r) => r.rank < me.rank).map((r) => r.score)
  const gap = above.length > 0 ? Math.min(...above) - me.score : null
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('rating.myPosition')}</h2>
      </CardHeader>
      <CardContent className="flex flex-wrap items-baseline gap-x-8 gap-y-2">
        <div className="text-stat">{t('rating.place', { place: me.rank, of: items.length })}</div>
        <div className="text-muted-foreground">
          {t('rating.score', { value: formatGpa(me.score) })}
        </div>
        <div className="text-muted-foreground">
          {gap === null ? t('rating.first') : t('rating.gap', { value: formatGpa(gap) })}
        </div>
      </CardContent>
    </Card>
  )
}
