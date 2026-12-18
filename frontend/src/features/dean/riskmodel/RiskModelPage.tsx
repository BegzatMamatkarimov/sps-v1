import { useTranslation } from 'react-i18next'
import { useRiskCompare, useRiskModel } from '@/api/riskModel'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { formatPercent } from '@/lib/format'
import { Skeleton } from '@/components/ui/skeleton'
import { AgreementMatrix } from './AgreementMatrix'
import { CoefficientsCard } from './CoefficientsCard'
import { DisagreementsCard } from './DisagreementsCard'
import { MetricCards } from './MetricCards'
import { RocCard } from './RocCard'

/** `/dean/risk-model`: how the trained model compares to the rules (docs/screens.md#dean-risk-model). */
export function DeanRiskModelPage() {
  const { t } = useTranslation('dean')
  const model = useRiskModel()
  const compare = useRiskCompare()

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('riskModel.title')} description={t('riskModel.description')} />
      {model.isError && (
        <ErrorState message={t('riskModel.loadError')} onRetry={() => void model.refetch()} />
      )}
      {model.isPending && <Skeleton className="h-64" />}
      {model.data && (
        <>
          <p className="text-caption">
            {t('riskModel.dataNote', {
              source: t(`riskModel.sources.${model.data.data.source}`, {
                defaultValue: model.data.data.source,
              }),
              trainN: model.data.data.trainN,
              testN: model.data.data.testN,
              rate: formatPercent(model.data.data.positiveRate * 100).replace('%', ''),
            })}
          </p>
          <MetricCards model={model.data} />
          <div className="grid gap-4 lg:grid-cols-2">
            <RocCard model={model.data} />
            <CoefficientsCard model={model.data} />
          </div>
        </>
      )}
      {compare.isError && (
        <ErrorState message={t('riskModel.compareError')} onRetry={() => void compare.refetch()} />
      )}
      {compare.isPending && <Skeleton className="h-48" />}
      {compare.data && (
        <div className="grid gap-4 lg:grid-cols-2">
          <AgreementMatrix compare={compare.data} />
          <DisagreementsCard compare={compare.data} />
        </div>
      )}
    </div>
  )
}
