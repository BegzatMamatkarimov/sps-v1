import { useTranslation } from 'react-i18next'
import type { RiskCompare } from '@/api/riskModel.types'
import { cn } from '@/lib/utils'
import { Card, CardContent, CardHeader } from '@/components/ui/card'

/** 3×3 table: rows are the rules' level, columns the model's; the diagonal is agreement. */
export function AgreementMatrix({ compare }: { compare: RiskCompare }) {
  const { t } = useTranslation(['dean', 'enums'])
  const percent = compare.total === 0 ? 0 : Math.round((compare.agree / compare.total) * 100)
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('dean:riskModel.matrix.title')}</h2>
        <p className="text-caption">
          {t('dean:riskModel.matrix.summary', {
            agree: compare.agree,
            total: compare.total,
            percent,
          })}
        </p>
      </CardHeader>
      <CardContent>
        <table className="w-full text-sm">
          <caption className="sr-only">{t('dean:riskModel.matrix.caption')}</caption>
          <thead>
            <tr>
              <th scope="col" className="text-caption p-2 text-left">
                {t('dean:riskModel.matrix.corner')}
              </th>
              {compare.levels.map((l) => (
                <th key={l} scope="col" className="p-2 text-center font-medium">
                  {t(`enums:risk.${l}`)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {compare.levels.map((rowLevel, i) => (
              <tr key={rowLevel}>
                <th scope="row" className="p-2 text-left font-medium">
                  {t(`enums:risk.${rowLevel}`)}
                </th>
                {compare.levels.map((colLevel, j) => {
                  const n = compare.matrix[i]?.[j] ?? 0
                  const diagonal = i === j
                  return (
                    <td
                      key={colLevel}
                      data-diagonal={diagonal}
                      className="p-2 text-center tabular-nums"
                    >
                      <span
                        className={cn(
                          'inline-flex min-w-10 justify-center rounded-md px-2 py-1 font-semibold',
                          n === 0 && 'text-muted-foreground',
                          n > 0 &&
                            (diagonal
                              ? 'bg-success/15 text-foreground'
                              : 'bg-warning/20 text-foreground'),
                        )}
                      >
                        {n}
                        {n > 0 && (
                          <span className="sr-only">
                            {' '}
                            {t(
                              diagonal
                                ? 'dean:riskModel.matrix.agree'
                                : 'dean:riskModel.matrix.differ',
                            )}
                          </span>
                        )}
                      </span>
                    </td>
                  )
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </CardContent>
    </Card>
  )
}
