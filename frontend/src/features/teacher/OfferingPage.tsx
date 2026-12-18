import { ArrowLeftIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useCallback, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { useOffering } from '@/api/teacher'
import { ApiError } from '@/api/client'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { AttendanceTab } from './AttendanceTab'
import { GradebookTab } from './GradebookTab'
import { StudentsTab } from './StudentsTab'
import { useLeaveGuard } from './useLeaveGuard'

const TABS = ['gradebook', 'attendance', 'students'] as const
type Tab = (typeof TABS)[number]

/** `/teacher/offerings/:id`: one subject of the teacher. The tab lives in the URL (?tab=). */
export function OfferingPage() {
  const { t } = useTranslation('teacher')
  const { id } = useParams()
  const [params, setParams] = useSearchParams()
  const query = useOffering(id)
  const [dirty, setDirty] = useState({ gradebook: 0, attendance: 0 })
  const leaveGuard = useLeaveGuard(dirty.gradebook + dirty.attendance > 0)
  const onGradebookDirty = useCallback((n: number) => setDirty((d) => ({ ...d, gradebook: n })), [])
  const onAttendanceDirty = useCallback(
    (n: number) => setDirty((d) => ({ ...d, attendance: n })),
    [],
  )
  const requested = params.get('tab')
  const tab: Tab = TABS.find((x) => x === requested) ?? 'gradebook'

  const back = (
    <Link
      to="/teacher"
      className="text-brand inline-flex min-h-10 items-center gap-1 text-sm hover:underline"
    >
      <ArrowLeftIcon className="size-4" aria-hidden /> {t('offering.back')}
    </Link>
  )

  if (query.isPending) return <Skeleton className="h-64 w-full" aria-busy="true" />
  if (query.isError) {
    const missing = query.error instanceof ApiError && query.error.status === 404
    return (
      <div className="flex flex-col gap-4">
        {back}
        <ErrorState
          message={missing ? t('offering.notFound') : undefined}
          onRetry={missing ? undefined : () => void query.refetch()}
        />
      </div>
    )
  }
  const { offering } = query.data
  return (
    <div className="flex flex-col gap-4">
      {back}
      <PageHeader
        title={offering.subject.name}
        description={t('offering.caption', {
          group: offering.groupName,
          semester: offering.semesterName,
        })}
      />
      <Tabs value={tab} onValueChange={(v) => setParams({ tab: v }, { replace: true })}>
        <TabsList aria-label={t('offering.tabs.label')}>
          {TABS.map((x) => (
            <TabsTrigger key={x} value={x}>
              {t(`offering.tabs.${x}`)}
            </TabsTrigger>
          ))}
        </TabsList>
        {/* every panel stays mounted: unsaved changes survive a switch of the tab */}
        <TabsContent value="gradebook" forceMount hidden={tab !== 'gradebook'}>
          <GradebookTab detail={query.data} onDirty={onGradebookDirty} />
        </TabsContent>
        <TabsContent value="attendance" forceMount hidden={tab !== 'attendance'}>
          <AttendanceTab offering={offering} onDirty={onAttendanceDirty} />
        </TabsContent>
        <TabsContent value="students" forceMount hidden={tab !== 'students'}>
          <StudentsTab students={query.data.students} />
        </TabsContent>
      </Tabs>
      {leaveGuard}
    </div>
  )
}
