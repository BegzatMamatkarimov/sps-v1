import { useTranslation } from 'react-i18next'
import type { StudentProfile } from '@/api/staff.types'
import { DataTable } from '@/components/DataTable'
import { EmptyState } from '@/components/EmptyState'
import { gradeColumns } from '@/features/student/grades/gradeColumns'
import { attendanceColumns } from '@/features/student/grades/attendanceColumns'
import { GpaTrendChart } from '@/features/student/dashboard/GpaTrendChart'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { debtSubjects } from '@/lib/riskReasons'
import { AchievementsList } from './AchievementsList'

const TABS = ['grades', 'trend', 'attendance', 'achievements'] as const
export type StudentTab = (typeof TABS)[number]

interface Props {
  profile: StudentProfile
  tab: StudentTab
  onTab: (tab: StudentTab) => void
}

/** Grades of the current semester, the GPA trend, attendance and achievements of one student. */
export function StudentTabs({ profile, tab, onTab }: Props) {
  const { t } = useTranslation('staff')
  const { t: tStudent } = useTranslation('student') // the shared column builders read the student namespace
  // debts come from the risk reasons of the API, never from a threshold of the browser
  const debts = debtSubjects(profile.summary.risk.reasons)
  return (
    <Tabs value={tab} onValueChange={(v) => onTab(v as StudentTab)}>
      <TabsList aria-label={t('tabs.label')}>
        {TABS.map((x) => (
          <TabsTrigger key={x} value={x}>
            {t(`tabs.${x}`)}
          </TabsTrigger>
        ))}
      </TabsList>
      <TabsContent value="grades">
        <DataTable
          columns={gradeColumns(tStudent, debts)}
          rows={profile.grades}
          getRowId={(r) => r.offeringId}
          empty={{ title: t('grades.empty') }}
          pageSize={50}
        />
      </TabsContent>
      <TabsContent value="trend">
        {profile.gpaTrend.items.length === 0 ? (
          <EmptyState title={t('trend.empty')} />
        ) : (
          <GpaTrendChart items={profile.gpaTrend.items} />
        )}
      </TabsContent>
      <TabsContent value="attendance">
        <DataTable
          columns={attendanceColumns(tStudent)}
          rows={profile.attendance.items}
          getRowId={(r) => r.offeringId}
          empty={{ title: t('attendance.empty') }}
          pageSize={50}
        />
      </TabsContent>
      <TabsContent value="achievements">
        <AchievementsList items={profile.achievements} />
      </TabsContent>
    </Tabs>
  )
}
