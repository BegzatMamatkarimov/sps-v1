import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { AssistantPage } from './AssistantPage'

export const assistantRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['STUDENT', 'TEACHER']} />,
    children: [
      { path: '/assistant', element: <AssistantPage />, handle: { crumb: 'nav:assistant' } },
    ],
  },
]
