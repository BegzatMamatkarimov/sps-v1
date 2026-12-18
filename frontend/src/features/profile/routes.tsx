import type { RouteObject } from 'react-router'
import { ProfilePage } from './ProfilePage'

/** Available to every authenticated role. */
export const profileRoutes: RouteObject[] = [
  { path: '/profile', element: <ProfilePage />, handle: { crumb: 'nav:profile' } },
]
