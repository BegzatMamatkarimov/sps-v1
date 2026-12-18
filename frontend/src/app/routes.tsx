import type { RouteObject } from 'react-router'
import { authRoutes } from '@/features/auth/routes'
import { profileRoutes } from '@/features/profile/routes'
import { studentRoutes } from '@/features/student/routes'
import { teacherRoutes } from '@/features/teacher/routes'
import { advisorRoutes } from '@/features/advisor/routes'
import { assistantRoutes } from '@/features/assistant/routes'
import { deanRoutes } from '@/features/dean/routes'
import { notificationRoutes } from '@/features/notifications/routes'
import { scheduleRoutes } from '@/features/schedule/routes'
import { AppShell } from '@/layouts/AppShell'
import { RequireAuth, RoleHomeRedirect } from './guards'
import { NotFoundPage } from './NotFoundPage'

export const routes: RouteObject[] = [
  ...authRoutes,
  {
    element: <RequireAuth />,
    children: [
      {
        element: <AppShell />,
        children: [
          { path: '/', element: <RoleHomeRedirect /> },
          ...studentRoutes,
          ...teacherRoutes,
          ...scheduleRoutes,
          ...notificationRoutes,
          ...advisorRoutes,
          ...profileRoutes,
          ...deanRoutes,
          ...assistantRoutes,
          { path: '*', element: <NotFoundPage />, handle: { crumb: 'errors:page404.title' } },
        ],
      },
    ],
  },
]
