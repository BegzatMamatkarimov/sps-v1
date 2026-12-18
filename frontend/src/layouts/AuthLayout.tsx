import { Outlet } from 'react-router'
import { LanguageSwitcher } from '@/components/LanguageSwitcher'
import { ThemeToggle } from '@/components/ThemeToggle'
import { Logo } from './Sidebar'

/** Centered card on `background`; the large brand mark above; language and theme at the bottom right. */
export function AuthLayout() {
  return (
    <div className="bg-background flex min-h-dvh flex-col items-center justify-center gap-8 p-4">
      <Logo size="lg" />
      <Outlet />
      <div className="fixed right-4 bottom-4 flex items-center gap-1">
        <LanguageSwitcher />
        <ThemeToggle />
      </div>
    </div>
  )
}
