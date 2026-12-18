import { useTranslation } from 'react-i18next'
import { Navigate, Outlet, useLocation } from 'react-router'
import { useMe } from '@/api/auth'
import { ROLE_HOME, type Role } from '@/api/common'
import { Skeleton } from '@/components/ui/skeleton'
import { ForbiddenPage } from './ForbiddenPage'

function Loading() {
  const { t } = useTranslation()
  return (
    <div role="status" aria-label={t('common:loading')} className="flex flex-col gap-4 p-6">
      <Skeleton className="h-8 w-48" />
      <Skeleton className="h-40 w-full" />
    </div>
  )
}

/** Anonymous visitors are sent to /login and come back afterwards. */
export function RequireAuth() {
  const { data: user, isPending } = useMe()
  const location = useLocation()
  if (isPending) return <Loading />
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />
  return <Outlet />
}

/** Renders the 403 page when the signed-in user has another role. */
export function RequireRole({ roles }: { roles: readonly Role[] }) {
  const { data: user, isPending } = useMe()
  if (isPending) return <Loading />
  if (!user) return <Navigate to="/login" replace />
  if (!roles.includes(user.role)) return <ForbiddenPage />
  return <Outlet />
}

/** `/` goes to the home of the user's role. */
export function RoleHomeRedirect() {
  const { data: user } = useMe()
  if (!user) return <Navigate to="/login" replace />
  return <Navigate to={ROLE_HOME[user.role]} replace />
}
