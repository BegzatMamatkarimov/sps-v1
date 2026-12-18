import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { PageHeader } from '@/components/PageHeader'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { GroupsTab } from './GroupsTab'
import { OfferingsTab } from './OfferingsTab'
import { SemestersTab } from './SemestersTab'
import { SubjectsTab } from './SubjectsTab'

const TABS = ['groups', 'subjects', 'semesters', 'offerings'] as const
type Tab = (typeof TABS)[number]

/** `/dean/structure`: groups, subjects and semesters. The open tab lives in the URL (`?tab=`). */
export function DeanStructurePage() {
  const { t } = useTranslation('dean')
  const [params, setParams] = useSearchParams()
  const tab: Tab = (TABS as readonly string[]).includes(params.get('tab') ?? '')
    ? (params.get('tab') as Tab)
    : 'groups'

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t('structure.title')} />
      <Tabs
        value={tab}
        onValueChange={(v) => setParams({ tab: v }, { replace: true })}
        className="gap-4"
      >
        <TabsList aria-label={t('structure.tabsLabel')}>
          {TABS.map((id) => (
            <TabsTrigger key={id} value={id}>
              {t(`structure.tabs.${id}`)}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value="groups">
          <GroupsTab />
        </TabsContent>
        <TabsContent value="subjects">
          <SubjectsTab />
        </TabsContent>
        <TabsContent value="semesters">
          <SemestersTab />
        </TabsContent>
        <TabsContent value="offerings">
          <OfferingsTab />
        </TabsContent>
      </Tabs>
    </div>
  )
}
