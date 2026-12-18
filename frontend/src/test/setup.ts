import '@testing-library/jest-dom/vitest'
import { afterAll, afterEach, beforeAll } from 'vitest'
import { cleanup } from '@testing-library/react'
import { initI18n, i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { resetTeacher } from '@/mocks/teacher'
import { resetAi } from '@/mocks/ai'
import { resetAchievements } from '@/mocks/achievements'
import { resetAdminUsers } from '@/mocks/admin'
import { resetEvents } from '@/mocks/events'
import { resetSettings } from '@/mocks/settings'
import { resetNotifications } from '@/mocks/notifications'
import { resetSchedule } from '@/mocks/schedule'
import { resetStructure } from '@/mocks/structure'
import { resetUploads } from '@/mocks/handlers/uploads'
import { setSession } from '@/mocks/handlers/auth'

beforeAll(async () => {
  server.listen({ onUnhandledFrame: 'error' })
  await initI18n('ru')
  await i18n.loadNamespaces([
    'profile',
    'student',
    'achievements',
    'advisor',
    'events',
    'assistant',
    'teacher',
    'staff',
    'dean',
    'schedule',
    'notifications',
  ]) // feature namespaces load lazily in the app
})
afterEach(async () => {
  cleanup()
  localStorage.clear()
  await i18n.changeLanguage('ru')
  server.resetHandlers()
  setSession(null)
  resetAchievements()
  resetEvents()
  resetAdminUsers()
  resetStructure()
  resetSchedule()
  resetNotifications()
  resetSettings()
  resetAi()
  resetTeacher()
  resetUploads()
})
afterAll(() => server.close())

// jsdom lacks these; Radix UI (dropdowns, selects, dialogs) and matchMedia users need them.
Element.prototype.hasPointerCapture ??= () => false
Element.prototype.setPointerCapture ??= () => {}
Element.prototype.releasePointerCapture ??= () => {}
Element.prototype.scrollIntoView ??= () => {}
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
}

// Default matchMedia: nothing matches except reduced motion, so counters and animations show their final state at once;
// tests that care install their own with mockMatchMedia().
window.matchMedia ??= ((query: string) => ({
  matches: query === '(prefers-reduced-motion: reduce)',
  media: query,
  onchange: null,
  addEventListener: () => {},
  removeEventListener: () => {},
  addListener: () => {},
  removeListener: () => {},
  dispatchEvent: () => false,
})) as unknown as typeof window.matchMedia
