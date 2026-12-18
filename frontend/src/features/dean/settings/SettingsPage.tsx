import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { useDeanSettings } from '@/api/settings'
import { numbersOf, riskMethodOf } from '@/api/settings.types'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { AssistantTab } from './AssistantTab'
import { NumbersTab } from './NumbersTab'
import { PointsTab } from './PointsTab'
import { RiskMethodCard } from './RiskMethodCard'
import { ScaleTab } from './ScaleTab'

const TABS = ['weights', 'risk', 'rating', 'scale', 'points', 'assistant'] as const
type Tab = (typeof TABS)[number]
const KEY_OF = { weights: 'score_weights', risk: 'risk', rating: 'rating' } as const

/** `/dean/settings`: every number the formulas use. One Save per tab; the open tab lives in the URL. */
export function DeanSettingsPage() {
  const { t } = useTranslation('dean')
  const [params, setParams] = useSearchParams()
  const query = useDeanSettings()
  const tab: Tab = (TABS as readonly string[]).includes(params.get('tab') ?? '')
    ? (params.get('tab') as Tab)
    : 'weights'
  const data = query.data

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('settings.title')} />
      {query.isError && (
        <ErrorState message={t('settings.loadError')} onRetry={() => void query.refetch()} />
      )}
      {query.isPending && <Skeleton className="h-64 max-w-xl" />}
      {data && (
        <Tabs
          value={tab}
          onValueChange={(v) => setParams({ tab: v }, { replace: true })}
          className="gap-4"
        >
          <TabsList aria-label={t('settings.tabsLabel')}>
            {TABS.map((id) => (
              <TabsTrigger key={id} value={id}>
                {t(`settings.tabs.${id}`)}
              </TabsTrigger>
            ))}
          </TabsList>
          {(['weights', 'risk', 'rating'] as const).map((id) => (
            <TabsContent key={id} value={id}>
              <NumbersTab
                // restart the form from the stored value after every save
                key={JSON.stringify(data.settings[KEY_OF[id]])}
                settingKey={KEY_OF[id]}
                value={numbersOf(data.settings, KEY_OF[id])}
              />
              {id === 'risk' && (
                <RiskMethodCard
                  key={riskMethodOf(data.settings)}
                  method={riskMethodOf(data.settings)}
                />
              )}
            </TabsContent>
          ))}
          <TabsContent value="scale">
            <ScaleTab key={JSON.stringify(data.gradeScale)} rows={data.gradeScale} />
          </TabsContent>
          <TabsContent value="points">
            <PointsTab
              key={JSON.stringify(data.achievementPoints)}
              cells={data.achievementPoints}
            />
          </TabsContent>
          <TabsContent value="assistant">
            <AssistantTab />
          </TabsContent>
        </Tabs>
      )}
    </div>
  )
}
