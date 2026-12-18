import { MenuIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Badge } from '@/components/ui/badge'
import { IconButton } from '@/components/IconButton'
import { LanguageSwitcher } from '@/components/LanguageSwitcher'
import { ThemeToggle } from '@/components/ThemeToggle'
import { NotificationBell } from '@/features/notifications/NotificationBell'
import { isMockMode } from '@/mocks/mode'
import { Breadcrumbs } from './Breadcrumbs'
import { UserMenu } from './UserMenu'

/** 56px topbar: menu button (below 1024px), breadcrumb, language, theme, user menu. */
export function Topbar({ onMenu }: { onMenu: () => void }) {
  const { t } = useTranslation('nav')
  return (
    <header className="bg-surface shadow-elevation-1 relative z-10 flex h-14 shrink-0 items-center gap-2 border-b px-4">
      <IconButton label={t('menu')} className="lg:hidden" onClick={onMenu}>
        <MenuIcon />
      </IconButton>
      <Breadcrumbs />
      <div className="flex-1" />
      {isMockMode() && <Badge variant="warning">{t('common:demoData')}</Badge>}
      <NotificationBell />
      <LanguageSwitcher />
      <ThemeToggle />
      <UserMenu />
    </header>
  )
}
