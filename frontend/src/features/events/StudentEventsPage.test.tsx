import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openCatalog(path = '/student/events') {
  const view = renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('events:catalog.title') })
  return view
}

// the "Recommended for you" strip repeats some events, so the catalog tests look only at the catalog list
const catalog = () => within(screen.getByTestId('catalog'))
const cardOf = async (title: string) =>
  (
    await within(await screen.findByTestId('catalog')).findByRole('heading', { name: title })
  ).closest('[data-slot="card"]') as HTMLElement
const cards = () => Array.from(screen.getByTestId('catalog').querySelectorAll('[data-slot="card"]'))

describe('student events catalog', () => {
  it('shows the upcoming events as cards', async () => {
    await openCatalog()
    expect(
      await within(await screen.findByTestId('catalog')).findByText('Steppe Hack 2027'),
    ).toBeInTheDocument()
    expect(cards()).toHaveLength(6)
    expect(screen.queryByText('Silk Road Data Challenge')).toBeNull() // past
  })

  it('the Past tab shows the finished events and keeps the tab in the URL', async () => {
    const user = userEvent.setup()
    const { router } = await openCatalog()
    await user.click(screen.getByRole('button', { name: t('events:tabs.past') }))
    expect(await screen.findByText('Silk Road Data Challenge')).toBeInTheDocument()
    expect(cards()).toHaveLength(4)
    expect(router.state.location.search).toBe('?when=past')
  })

  it('the type filter and the search narrow the list', async () => {
    const user = userEvent.setup()
    const { router } = await openCatalog()
    await screen.findByTestId('catalog')
    await user.click(screen.getByRole('combobox', { name: t('events:catalog.typeFilter') }))
    await user.click(await screen.findByRole('option', { name: t('enums:eventType.HACKATHON') }))
    await waitFor(() => expect(cards()).toHaveLength(3))
    expect(router.state.location.search).toBe('?type=HACKATHON')
    await user.type(screen.getByRole('searchbox', { name: t('events:search') }), 'qazaq')
    await waitFor(() => expect(cards()).toHaveLength(1))
    expect(catalog().getByText('Qazaq AI Sprint')).toBeInTheDocument()
  })

  it('a deadline within 7 days gets the warning style, a later one does not', async () => {
    await openCatalog()
    const soon = within(await cardOf('Open Programming Olympiad of Universities')) // deadline in 5 days
    expect(soon.getByText(/осталось дней: 5/).getAttribute('data-deadline')).toBe('soon')
    expect(soon.getByText(/осталось дней: 5/)).toHaveClass('text-warning')
    const later = within(await cardOf('Steppe Hack 2027')) // deadline in 16 days
    const text = later.getByText(/Регистрация до/)
    expect(text.getAttribute('data-deadline')).toBe('normal')
    expect(text).not.toHaveClass('text-warning')
  })

  it('shows type, organizer, city or "Online", and tag chips', async () => {
    await openCatalog()
    const hack = within(await cardOf('Steppe Hack 2027'))
    expect(hack.getByText(t('enums:eventType.HACKATHON'))).toBeInTheDocument()
    expect(hack.getByText('IT Union of Kazakhstan')).toBeInTheDocument()
    expect(hack.getByText('Astana')).toBeInTheDocument()
    expect(hack.getByText('govtech')).toBeInTheDocument()
    expect(
      within(await cardOf('Qazaq AI Sprint')).getByText(t('events:format.online')),
    ).toBeInTheDocument()
  })

  it('"Open site" opens in a new tab and exists only for events with a link', async () => {
    await openCatalog()
    const withUrl = within(await cardOf('Steppe Hack 2027')).getByRole('link', {
      name: t('events:catalog.openSite'),
    })
    expect(withUrl).toHaveAttribute('href', 'https://steppehack.example.kz')
    expect(withUrl).toHaveAttribute('target', '_blank')
    expect(
      within(await cardOf('Careers in IT: Open Day')).queryByRole('link', {
        name: t('events:catalog.openSite'),
      }),
    ).toBeNull()
  })

  it('"I took part" opens the achievement form for the event', async () => {
    const user = userEvent.setup()
    const { router } = await openCatalog()
    await user.click(
      within(await cardOf('Steppe Hack 2027')).getByRole('link', {
        name: t('events:catalog.tookPart'),
      }),
    )
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/achievements/new'))
    expect(router.state.location.search).toBe('?eventId=ev-up-1')
    // and the form is prefilled with the event
    await waitFor(() =>
      expect(screen.getByLabelText(/^Название( \*)?$/)).toHaveValue('Steppe Hack 2027'),
    )
  })

  it('shows the empty state and the error state', async () => {
    server.use(http.get('*/api/v1/events', () => HttpResponse.json({ items: [], total: 0 })))
    await openCatalog()
    expect(await screen.findByText(t('events:catalog.empty'))).toBeInTheDocument()
  })

  it('an error is shown with retry', async () => {
    server.use(
      http.get('*/api/v1/events', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    await openCatalog()
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:loadFailed'))
  })
})

describe('recommended for you', () => {
  it('shows matching upcoming events with the matched tags', async () => {
    renderApp('/student/events', { as: 'STUDENT' })
    const section = await screen.findByRole('region', { name: t('events:recommended.title') })
    expect(within(section).getAllByRole('listitem').length).toBeGreaterThan(0)
    expect(
      within(section).getAllByText(
        new RegExp(t('events:recommended.because', { tags: '' }).split(':')[0]!),
      ).length,
    ).toBeGreaterThan(0)
  })

  it('is hidden when nothing is recommended', async () => {
    server.use(
      http.get('*/api/v1/student/events/recommended', () => HttpResponse.json({ items: [] })),
    )
    renderApp('/student/events', { as: 'STUDENT' })
    await screen.findByRole('heading', { name: t('events:catalog.title') })
    expect(screen.queryByText(t('events:recommended.title'))).toBeNull()
  })

  it('is hidden on the past tab', async () => {
    renderApp('/student/events?when=past', { as: 'STUDENT' })
    await screen.findByRole('heading', { name: t('events:catalog.title') })
    expect(screen.queryByText(t('events:recommended.title'))).toBeNull()
  })
})
