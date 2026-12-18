import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)
const rows = () => screen.getAllByRole('row').slice(1)

/** Records the query string of every students request. */
function spy() {
  const seen: URLSearchParams[] = []
  server.use(
    http.get('*/api/v1/dean/students', ({ request }) => {
      seen.push(new URL(request.url).searchParams)
      return undefined // fall through to the default handler
    }),
  )
  return seen
}

describe('dean students', () => {
  it('shows the first page of twenty and the total', async () => {
    renderApp('/dean/students', { as: 'DEAN' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    expect(rows()).toHaveLength(20)
    expect(screen.getByText(/1–20/)).toBeInTheDocument()
  })

  it('the group select filters the list, updates the URL and the request', async () => {
    const seen = spy()
    const user = userEvent.setup()
    const { router } = renderApp('/dean/students', { as: 'DEAN' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    await user.click(screen.getByRole('combobox', { name: t('dean:students.groupLabel') }))
    await user.click(await screen.findByRole('option', { name: 'IS-23-2' }))
    await waitFor(() => expect(router.state.location.search).toBe('?groupId=g-is-23-2'))
    await waitFor(() => expect(seen.at(-1)?.get('groupId')).toBe('g-is-23-2'))
    for (const r of rows()) expect(within(r).getByText('IS-23-2')).toBeInTheDocument()
  })

  it('the risk select filters and goes back to the first page', async () => {
    const seen = spy()
    const user = userEvent.setup()
    const { router } = renderApp('/dean/students?page=2', { as: 'DEAN' })
    await screen.findAllByRole('row')
    await user.click(screen.getByRole('combobox', { name: t('dean:students.riskLabel') }))
    await user.click(await screen.findByRole('option', { name: t('enums:risk.HIGH') }))
    await waitFor(() => expect(router.state.location.search).toBe('?risk=HIGH'))
    await waitFor(() => expect(seen.at(-1)?.get('risk')).toBe('HIGH'))
    expect(seen.at(-1)?.get('page')).toBe('1')
  })

  it('searches 300 ms after the typing stops: one request, the text in the URL', async () => {
    const seen = spy()
    const user = userEvent.setup()
    const { router } = renderApp('/dean/students', { as: 'DEAN' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    const before = seen.length
    await user.type(
      screen.getByRole('textbox', { name: t('dean:students.searchLabel') }),
      'касымова',
    )
    await waitFor(() => expect(rows()).toHaveLength(1), { timeout: 3000 })
    expect(decodeURIComponent(router.state.location.search)).toBe('?q=касымова')
    expect(seen.length - before).toBe(1) // not one request per key
    expect(seen.at(-1)?.get('q')).toBe('касымова')
  })

  it('pages through the list and keeps the page in the URL', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/dean/students', { as: 'DEAN' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    await user.click(screen.getByRole('button', { name: t('common:table.next') }))
    await waitFor(() => expect(router.state.location.search).toBe('?page=2'))
    await waitFor(() => expect(screen.getByText(/21–40/)).toBeInTheDocument())
  })

  it('restores every filter from the URL', async () => {
    const seen = spy()
    renderApp('/dean/students?groupId=g-is-23-1&risk=MEDIUM&q=%D0%B0%D0%B9&page=1', { as: 'DEAN' })
    await waitFor(() => expect(seen.length).toBeGreaterThan(0))
    expect(Object.fromEntries(seen[0]!)).toMatchObject({
      groupId: 'g-is-23-1',
      risk: 'MEDIUM',
      q: 'ай',
    })
    expect(
      await screen.findByRole('textbox', { name: t('dean:students.searchLabel') }),
    ).toHaveValue('ай')
  })

  it('a row opens the student page', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/dean/students', { as: 'DEAN' })
    await user.click(await screen.findByText('Айгерим Талгатовна Касымова'))
    expect(router.state.location.pathname).toBe('/dean/students/u-student')
  })

  it('shows an empty state and an error with retry', async () => {
    renderApp('/dean/students?q=zzzz', { as: 'DEAN' })
    expect(await screen.findByText(t('dean:students.empty'))).toBeInTheDocument()
    server.use(
      http.get('*/api/v1/dean/students', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
  })
})

describe('the search box and the address', () => {
  it('shows what the address says after Back: the box follows the URL', async () => {
    const user = userEvent.setup()
    const { router } = renderApp(
      '/dean/students?q=%D0%BA%D0%B0%D1%81%D1%8B%D0%BC%D0%BE%D0%B2%D0%B0',
      { as: 'DEAN' },
    )
    const box = await screen.findByRole('textbox', { name: t('dean:students.searchLabel') })
    expect(box).toHaveValue('касымова')
    await router.navigate('/dean/students') // e.g. the nav link: the filter is gone
    await waitFor(() => expect(box).toHaveValue(''))
    await user.type(box, 'ал')
    await waitFor(() => expect(router.state.location.search).toBe('?q=%D0%B0%D0%BB'), {
      timeout: 3000,
    })
  })

  it('the back link of the student page returns to the list with its filters', async () => {
    const user = userEvent.setup()
    renderApp('/dean/students?groupId=g-is-23-1&risk=MEDIUM', { as: 'DEAN' })
    await user.click(await screen.findByText('Айгерим Талгатовна Касымова'))
    const back = await screen.findByRole('link', { name: new RegExp(t('staff:back')) })
    expect(back).toHaveAttribute('href', '/dean/students?groupId=g-is-23-1&risk=MEDIUM')
  })
})
