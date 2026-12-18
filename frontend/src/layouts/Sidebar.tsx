import { PanelLeftCloseIcon, PanelLeftOpenIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { NavItem } from '@/app/nav'
import { IconButton } from '@/components/IconButton'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { NavList } from './NavList'

/** The brand mark carries the one accent gradient; `size="lg"` is the larger mark of the login page. */
export function Logo({ compact, size = 'md' }: { compact?: boolean; size?: 'md' | 'lg' }) {
  const large = size === 'lg'
  return (
    <div className={cn('flex items-center gap-2', large ? 'flex-col gap-3' : 'h-14 px-4')}>
      <div
        aria-hidden
        className={cn(
          'bg-accent-gradient text-primary-foreground shadow-elevation-1 flex shrink-0 items-center justify-center font-semibold',
          large ? 'size-14 rounded-2xl text-2xl' : 'size-8 rounded-md text-sm',
        )}
      >
        S
      </div>
      {!compact && <span className={large ? 'text-page-title' : 'text-section-title'}>SPS</span>}
    </div>
  )
}

interface SidebarProps {
  items: NavItem[]
  collapsed: boolean
  onToggle: () => void
}

/** Desktop sidebar: 240px, 64px collapsed. Hidden below 1024px (the drawer takes over). */
export function Sidebar({ items, collapsed, onToggle }: SidebarProps) {
  const { t } = useTranslation('nav')
  return (
    <aside
      className={cn(
        'bg-surface hidden shrink-0 flex-col border-r transition-[width] duration-(--duration-base) lg:flex',
        collapsed ? 'w-16' : 'w-60',
      )}
    >
      <Logo compact={collapsed} />
      <nav aria-label={t('main')} className="flex-1 overflow-y-auto px-3 py-2">
        <NavList items={items} compact={collapsed} />
      </nav>
      <div className="border-t p-3">
        {collapsed ? (
          <IconButton label={t('expand')} aria-expanded={false} onClick={onToggle}>
            <PanelLeftOpenIcon />
          </IconButton>
        ) : (
          <Button variant="ghost" className="w-full justify-start" onClick={onToggle} aria-expanded>
            <PanelLeftCloseIcon />
            {t('collapse')}
          </Button>
        )}
      </div>
    </aside>
  )
}
