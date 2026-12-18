import { ShieldOffIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { ErrorPage } from './ErrorPage'

export function ForbiddenPage() {
  const { t } = useTranslation()
  return (
    <ErrorPage
      icon={ShieldOffIcon}
      title={t('errors:page403.title')}
      text={t('errors:page403.text')}
    />
  )
}
