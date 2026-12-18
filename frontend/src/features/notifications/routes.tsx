import type { RouteObject } from 'react-router'
import { NotificationsPage } from './NotificationsPage'

// Every signed-in role has a bell, so the page needs no role guard (the shell already requires a session).
export const notificationRoutes: RouteObject[] = [
  {
    path: '/notifications',
    element: <NotificationsPage />,
    handle: { crumb: 'nav:notifications' },
  },
]
