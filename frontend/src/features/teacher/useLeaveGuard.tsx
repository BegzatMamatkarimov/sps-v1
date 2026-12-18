import { useEffect, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useBlocker } from 'react-router'
import { ConfirmDialog } from '@/components/ConfirmDialog'

/**
 * Asks before the user leaves a page with unsaved changes (another route, closing the tab).
 * Returns the confirmation dialog to render. A router allows one blocker, so the page owns it
 * and its tabs only report how many changes they hold.
 */
export function useLeaveGuard(unsaved: boolean): ReactNode {
  const { t } = useTranslation('teacher')
  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      unsaved && currentLocation.pathname !== nextLocation.pathname,
  )
  useEffect(() => {
    if (!unsaved) return
    const warn = (e: BeforeUnloadEvent) => e.preventDefault()
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [unsaved])
  return (
    <ConfirmDialog
      open={blocker.state === 'blocked'}
      onOpenChange={(open) => !open && blocker.state === 'blocked' && blocker.reset()}
      title={t('gradebook.leaveTitle')}
      description={t('gradebook.leaveText')}
      confirmLabel={t('gradebook.leaveGo')}
      destructive
      onConfirm={() => blocker.state === 'blocked' && blocker.proceed()}
    />
  )
}
