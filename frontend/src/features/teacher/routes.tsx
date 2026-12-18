import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { TeacherDashboardPage } from './DashboardPage'
import { OfferingPage } from './OfferingPage'

export const teacherRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['TEACHER']} />,
    children: [
      { path: '/teacher', element: <TeacherDashboardPage />, handle: { crumb: 'nav:dashboard' } },
      {
        path: '/teacher/offerings/:id',
        element: <OfferingPage />,
        handle: { crumb: 'teacher:offering.crumb' },
      },
    ],
  },
]
