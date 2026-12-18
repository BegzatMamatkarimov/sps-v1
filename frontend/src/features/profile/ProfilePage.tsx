import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/auth'
import { PageHeader } from '@/components/PageHeader'
import { AccountCard } from './AccountCard'
import { PasswordCard } from './PasswordCard'
import { PreferencesCard } from './PreferencesCard'

export function ProfilePage() {
  const { t } = useTranslation('profile', { useSuspense: true })
  const { data: user } = useMe()
  if (!user) return null
  return (
    <div className="flex flex-col gap-8">
      <PageHeader title={t('title')} />
      <div className="grid gap-4 lg:grid-cols-2">
        <AccountCard user={user} />
        <PreferencesCard />
        <PasswordCard />
      </div>
    </div>
  )
}
