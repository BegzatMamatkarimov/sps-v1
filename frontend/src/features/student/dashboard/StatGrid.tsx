import { useTranslation } from 'react-i18next'
import type { StudentSummary } from '@/api/student.types'
import { StatCard } from '@/components/StatCard'
import { formatGpa, formatPercent } from '@/lib/format'

/** Four clickable cards: GPA, attendance, rating place, achievement points. */
export function StatGrid({ summary }: { summary: StudentSummary }) {
  const { t } = useTranslation('student')
  const { rank, achievements } = summary
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <StatCard
        to="/student/grades"
        label={t('stats.gpa')}
        value={formatGpa(summary.gpa)}
        animateTo={summary.gpa ?? undefined}
        format={formatGpa}
        hero
        sub={t('stats.gpaSub', { value: formatGpa(summary.semesterGpa) })}
      />
      <StatCard
        to="/student/attendance"
        label={t('stats.attendance')}
        value={formatPercent(summary.attendanceRate)}
        sub={t('stats.attendanceSub')}
      />
      <StatCard
        to="/student/rating"
        label={t('stats.rating')}
        value={t('stats.ratingPlace', { place: rank.gpa.place, of: rank.gpa.of })}
        sub={t('stats.ratingMode')}
      />
      <StatCard
        to="/student/achievements"
        label={t('stats.points')}
        value={achievements.points}
        sub={t('stats.pointsSub', { count: achievements.pending })}
      />
    </div>
  )
}
