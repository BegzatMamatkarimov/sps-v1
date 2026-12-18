import { Suspense, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Outlet, useMatches } from 'react-router'
import { useMe } from '@/api/auth'
import { navFor } from '@/app/nav'
import { Skeleton } from '@/components/ui/skeleton'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import type { RouteHandle } from './Breadcrumbs'
import { NavList } from './NavList'
import { Logo, Sidebar } from './Sidebar'
import { Topbar } from './Topbar'
import { useSidebarCollapsed } from './useSidebarCollapsed'

/** Sidebar + topbar + content. Below 1024px the sidebar becomes a drawer. */
export function AppShell() {
  // the namespaces of the breadcrumb keys are lazy: load them here so the tab title never shows a bare key
  const { t } = useTranslation(['nav', 'staff', 'teacher'], { useSuspense: false })
  const { data: user } = useMe()
  const { collapsed, toggle } = useSidebarCollapsed()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const items = user ? navFor(user.role) : []
  // the tab shows the page the breadcrumb ends with
  const crumbs = useMatches().flatMap((m) =>
    (m.handle as RouteHandle | undefined)?.crumb ? [(m.handle as RouteHandle).crumb!] : [],
  )
  const last = crumbs.at(-1)
  useDocumentTitle(last ? t(last) : undefined)

  return (
    <div className="flex h-dvh overflow-hidden">
      <Sidebar items={items} collapsed={collapsed} onToggle={toggle} />
      <Sheet open={drawerOpen} onOpenChange={setDrawerOpen}>
        <SheetContent side="left" className="w-60 p-0 lg:hidden" aria-describedby={undefined}>
          <SheetTitle className="sr-only">{t('menu')}</SheetTitle>
          <SheetDescription className="sr-only">{t('main')}</SheetDescription>
          <Logo />
          <nav aria-label={t('main')} className="px-3 py-2">
            <NavList items={items} onNavigate={() => setDrawerOpen(false)} />
          </nav>
        </SheetContent>
      </Sheet>
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar onMenu={() => setDrawerOpen(true)} />
        <main className="flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-[1200px] p-4 sm:p-6">
            <Suspense fallback={<Skeleton className="h-40 w-full" />}>
              <Outlet />
            </Suspense>
          </div>
        </main>
      </div>
    </div>
  )
}
