import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { SchedulePage } from './SchedulePage'

export const scheduleRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['STUDENT', 'TEACHER']} />,
    children: [{ path: '/schedule', element: <SchedulePage />, handle: { crumb: 'nav:schedule' } }],
  },
]
