import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { AchievementDetailPage } from '@/features/achievements/AchievementDetailPage'
import { AchievementFormPage } from '@/features/achievements/AchievementFormPage'
import { AchievementsPage } from '@/features/achievements/AchievementsPage'
import { StudentEventsPage } from '@/features/events/StudentEventsPage'
import { AttendancePage } from './AttendancePage'
import { DashboardPage } from './DashboardPage'
import { GradesPage } from './GradesPage'
import { RatingPage } from './RatingPage'

export const studentRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['STUDENT']} />,
    children: [
      { path: '/student', element: <DashboardPage />, handle: { crumb: 'nav:dashboard' } },
      {
        path: '/student/attendance',
        element: <AttendancePage />,
        handle: { crumb: 'nav:attendance' },
      },
      {
        path: '/student/achievements',
        element: <AchievementsPage />,
        handle: { crumb: 'nav:achievements' },
      },
      {
        path: '/student/achievements/new',
        element: <AchievementFormPage />,
        handle: { crumb: 'nav:achievements' },
      },
      {
        path: '/student/achievements/:id/edit',
        element: <AchievementFormPage />,
        handle: { crumb: 'nav:achievements' },
      },
      {
        path: '/student/achievements/:id',
        element: <AchievementDetailPage />,
        handle: { crumb: 'nav:achievements' },
      },
      { path: '/student/events', element: <StudentEventsPage />, handle: { crumb: 'nav:events' } },
      { path: '/student/rating', element: <RatingPage />, handle: { crumb: 'nav:rating' } },
      { path: '/student/grades', element: <GradesPage />, handle: { crumb: 'nav:grades' } },
    ],
  },
]
