import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { DEMO_ACCOUNTS } from './demoAccounts'

/** Four ghost chips; a click fills the email and password of the demo account. */
export function DemoAccounts({ onPick }: { onPick: (email: string) => void }) {
  const { t } = useTranslation()
  return (
    <div className="mt-6 text-center">
      <p className="text-caption mb-2">{t('auth:demoAccounts')}</p>
      <div className="flex flex-wrap justify-center gap-2">
        {DEMO_ACCOUNTS.map(({ role, email }) => (
          <Button key={role} type="button" variant="ghost" size="sm" onClick={() => onPick(email)}>
            {t(`common:roles.${role}`)}
          </Button>
        ))}
      </div>
    </div>
  )
}
