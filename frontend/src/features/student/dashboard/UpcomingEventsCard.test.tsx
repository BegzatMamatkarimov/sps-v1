import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { demoUsers } from '@/mocks/data'
import { setSession } from '@/mocks/handlers/auth'
import { renderUi } from '@/test/renderUi'
import { UpcomingEventsCard } from './UpcomingEventsCard'

describe('UpcomingEventsCard', () => {
  // Feature namespaces load lazily: the dashboard may be the first screen that needs `events`.
  it('loads the events namespace by itself instead of showing a raw key', async () => {
    setSession(demoUsers.STUDENT)
    i18n.removeResourceBundle('ru', 'events')
    // i18next remembers that the namespace was loaded; forget it so the component has to ask again
    const state = i18n.services.backendConnector.state as Record<string, number>
    delete state['ru|events']
    expect(i18n.hasResourceBundle('ru', 'events')).toBe(false)
    renderUi(<UpcomingEventsCard />)
    expect(await screen.findAllByText(/^Регистрация до /)).not.toHaveLength(0)
    expect(screen.queryByText(/catalog\.deadline/)).not.toBeInTheDocument()
  })
})
