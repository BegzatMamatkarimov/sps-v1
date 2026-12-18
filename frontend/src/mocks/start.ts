import { isMockMode } from './mode'

/** Starts the MSW service worker before the first render when VITE_MOCK=1; otherwise does nothing. */
export async function startMocking(): Promise<void> {
  if (!isMockMode()) return
  const { worker } = await import('./browser')
  await worker.start({ onUnhandledFrame: 'bypass', quiet: true })
}
