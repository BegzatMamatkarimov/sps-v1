import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { DeanEventsPage } from '@/features/events/DeanEventsPage'
import { StaffStudentPage } from '@/features/staff/StudentPage'
import { DeanAnalyticsPage } from './AnalyticsPage'
import { DeanImportPage } from './import/ImportPage'
import { DeanSchedulePage } from './schedule/SchedulePage'
import { DeanRiskModelPage } from './riskmodel/RiskModelPage'
import { DeanSettingsPage } from './settings/SettingsPage'
import { DeanStructurePage } from './structure/StructurePage'
import { DeanStudentsPage } from './StudentsPage'
import { DeanUsersPage } from './UsersPage'

export const deanRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['DEAN']} />,
    children: [
      { path: '/dean', element: <DeanAnalyticsPage />, handle: { crumb: 'nav:analytics' } },
      { path: '/dean/students', element: <DeanStudentsPage />, handle: { crumb: 'nav:students' } },
      {
        path: '/dean/students/:id',
        element: <StaffStudentPage />,
        handle: { crumb: 'staff:crumb' },
      },
      { path: '/dean/users', element: <DeanUsersPage />, handle: { crumb: 'nav:users' } },
      {
        path: '/dean/structure',
        element: <DeanStructurePage />,
        handle: { crumb: 'nav:structure' },
      },
      {
        path: '/dean/schedule',
        element: <DeanSchedulePage />,
        handle: { crumb: 'nav:schedule' },
      },
      { path: '/dean/import', element: <DeanImportPage />, handle: { crumb: 'nav:import' } },
      {
        path: '/dean/settings',
        element: <DeanSettingsPage />,
        handle: { crumb: 'nav:settings' },
      },
      {
        path: '/dean/risk-model',
        element: <DeanRiskModelPage />,
        handle: { crumb: 'nav:riskModel' },
      },
      { path: '/dean/events', element: <DeanEventsPage />, handle: { crumb: 'nav:events' } },
    ],
  },
]
