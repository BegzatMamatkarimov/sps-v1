import { CircleAlertIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

interface ErrorStateProps {
  onRetry?: () => void
  /** Overrides the default "Could not load data". */
  message?: string
}

export function ErrorState({ onRetry, message }: ErrorStateProps) {
  const { t } = useTranslation()
  return (
    <div
      role="alert"
      className="flex flex-col items-center justify-center gap-3 px-6 py-12 text-center"
    >
      <CircleAlertIcon className="text-muted-foreground size-10" aria-hidden />
      <p className="text-section-title">{message ?? t('errors:loadFailed')}</p>
      {onRetry && (
        <Button variant="secondary" onClick={onRetry}>
          {t('common:retry')}
        </Button>
      )}
    </div>
  )
}
