import { useTranslation } from 'react-i18next'
import type { User } from '@/api/common'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { initials } from '@/lib/format'

function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-wrap justify-between gap-x-4 gap-y-1 py-2">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-medium">{children}</dd>
    </div>
  )
}

/** Read-only account data. */
export function AccountCard({ user }: { user: User }) {
  const { t } = useTranslation('profile')
  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('account.title')}</h2>
      </CardHeader>
      <CardContent>
        <div className="mb-3 flex items-center gap-3">
          <Avatar className="size-12">
            <AvatarFallback className="bg-muted">{initials(user.fullName)}</AvatarFallback>
          </Avatar>
          <p className="text-section-title">{user.fullName}</p>
        </div>
        <dl className="divide-y">
          <Row label={t('account.email')}>{user.email}</Row>
          <Row label={t('account.role')}>{t(`common:roles.${user.role}`)}</Row>
          {user.group && <Row label={t('account.group')}>{user.group.name}</Row>}
          {user.studentNumber && (
            <Row label={t('account.studentNumber')}>
              <span className="font-mono">{user.studentNumber}</span>
            </Row>
          )}
        </dl>
      </CardContent>
    </Card>
  )
}
