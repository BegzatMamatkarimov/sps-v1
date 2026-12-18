import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createBrowserRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { setUnauthorizedHandler } from '@/api/client'
import { Toaster } from '@/components/ui/sonner'
import { I18nSync } from '@/app/I18nSync'
import { routes } from '@/app/routes'
import { ThemeProvider } from '@/app/ThemeProvider'
import { initI18n } from '@/i18n'
import { startMocking } from '@/mocks/start'
import '@/styles/globals.css'

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
})
const router = createBrowserRouter(routes)

// Any 401 means the session is gone: forget cached data and go to the login page.
setUnauthorizedHandler(() => {
  queryClient.clear()
  if (router.state.location.pathname !== '/login') void router.navigate('/login', { replace: true })
})

await startMocking()
await initI18n()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <I18nSync />
        <Toaster />
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
)
