import { render } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { setUnauthorizedHandler } from '@/api/client'
import type { Role } from '@/api/common'
import { Toaster } from '@/components/ui/sonner'
import { I18nSync } from '@/app/I18nSync'
import { routes } from '@/app/routes'
import { ThemeProvider } from '@/app/ThemeProvider'
import { demoUsers } from '@/mocks/data'
import { setSession } from '@/mocks/handlers/auth'

/** Renders the whole app at `path`; `as` pre-signs a demo user in (otherwise anonymous). */
export function renderApp(path: string, options: { as?: Role } = {}) {
  if (options.as) setSession(demoUsers[options.as])
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  setUnauthorizedHandler(() => {
    queryClient.clear()
    if (router.state.location.pathname !== '/login')
      void router.navigate('/login', { replace: true })
  })
  const view = render(
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <I18nSync />
        <Toaster />
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  )
  return { ...view, router, queryClient }
}
