import { FileQuestionIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { ErrorPage } from './ErrorPage'

export function NotFoundPage() {
  const { t } = useTranslation()
  return (
    <ErrorPage
      icon={FileQuestionIcon}
      title={t('errors:page404.title')}
      text={t('errors:page404.text')}
    />
  )
}
