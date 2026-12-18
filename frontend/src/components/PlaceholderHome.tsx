import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/auth'
import type { Role } from '@/api/common'
import { PageHeader } from '@/components/PageHeader'

// Temporary role home used until the real dashboards arrive in later stages.
export function PlaceholderHome({ role }: { role: Role }) {
  const { t } = useTranslation()
  const { data: user } = useMe()
  return (
    <PageHeader
      title={t('common:homeOf', { role: t(`common:roles.${role}`) })}
      description={user?.fullName}
    />
  )
}
