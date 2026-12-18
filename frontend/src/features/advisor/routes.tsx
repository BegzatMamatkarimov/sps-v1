import type { RouteObject } from 'react-router'
import { RequireRole } from '@/app/guards'
import { AdvisorDashboardPage } from './DashboardPage'
import { AdvisorRatingPage } from './RatingPage'
import { ReviewsPage } from './ReviewsPage'
import { StaffStudentPage } from '@/features/staff/StudentPage'
import { AdvisorStudentsPage } from './StudentsPage'

export const advisorRoutes: RouteObject[] = [
  {
    element: <RequireRole roles={['ADVISOR']} />,
    children: [
      { path: '/advisor', element: <AdvisorDashboardPage />, handle: { crumb: 'nav:dashboard' } },
      {
        path: '/advisor/students',
        element: <AdvisorStudentsPage />,
        handle: { crumb: 'nav:students' },
      },
      {
        path: '/advisor/students/:id',
        element: <StaffStudentPage />,
        handle: { crumb: 'staff:crumb' },
      },
      { path: '/advisor/reviews', element: <ReviewsPage />, handle: { crumb: 'nav:reviews' } },
      { path: '/advisor/rating', element: <AdvisorRatingPage />, handle: { crumb: 'nav:rating' } },
    ],
  },
]
