import { useTranslation } from 'react-i18next'
import { Navigate, useLocation, useNavigate } from 'react-router'
import { useMe } from '@/api/auth'
import { ROLE_HOME, type Role } from '@/api/common'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { LoginForm } from './LoginForm'

/** Back to the page the visitor asked for, but only if it belongs to the role (else the role home). */
function landingFor(from: string | undefined, role: Role): string {
  const home = ROLE_HOME[role]
  const own = from === home || from?.startsWith(`${home}/`) || from === '/profile'
  return from && own ? from : home
}

export function LoginPage() {
  const { t } = useTranslation('auth')
  useDocumentTitle(t('title'))
  const { data: me } = useMe()
  const navigate = useNavigate()
  const location = useLocation()

  const from = (location.state as { from?: string } | null)?.from

  // authenticated users are redirected to the page they asked for, or to the role home
  if (me) return <Navigate to={landingFor(from, me.role)} replace />

  return (
    <Card className="shadow-elevation-2 w-full max-w-[400px]">
      <CardHeader>
        <h1 className="text-page-title">{t('title')}</h1>
        <p className="text-caption">{t('subtitle')}</p>
      </CardHeader>
      <CardContent>
        <LoginForm onSuccess={(user) => navigate(landingFor(from, user.role), { replace: true })} />
      </CardContent>
    </Card>
  )
}
