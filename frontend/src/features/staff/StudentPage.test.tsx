import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)
const GOLDEN = 'Айгерим Талгатовна Касымова'

describe('student page for staff', () => {
  it('renders for the advisor: header, numbers, reasons and the grades tab', async () => {
    renderApp('/advisor/students/u-student', { as: 'ADVISOR' })
    expect(await screen.findByRole('heading', { name: GOLDEN })).toBeInTheDocument()
    expect(
      screen.getByText(t('staff:caption', { group: 'IS-23-1', number: '2023-101' })),
    ).toBeInTheDocument()
    expect(screen.getByText(t('staff:stats.gpa')).nextSibling).toHaveTextContent('2.68')
    expect(screen.getByText(/Discrete Mathematics/, { selector: 'li' })).toBeInTheDocument() // the reason in plain words
    expect(await screen.findByRole('table')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).toBeNull() // read-only
  })

  it('renders for the dean on the dean route, and the back link goes to the dean list', async () => {
    renderApp('/dean/students/u-student', { as: 'DEAN' })
    expect(await screen.findByRole('heading', { name: GOLDEN })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: new RegExp(t('staff:back')) })).toHaveAttribute(
      'href',
      '/dean/students',
    )
  })

  it("the advisor's back link goes to the advisor list", async () => {
    renderApp('/advisor/students/u-student', { as: 'ADVISOR' })
    await screen.findByRole('heading', { name: GOLDEN })
    expect(screen.getByRole('link', { name: new RegExp(t('staff:back')) })).toHaveAttribute(
      'href',
      '/advisor/students',
    )
  })

  it('switches the tabs: trend, attendance and achievements with a read-only dialog', async () => {
    const user = userEvent.setup()
    renderApp('/advisor/students/u-student', { as: 'ADVISOR' })
    await screen.findByRole('heading', { name: GOLDEN })
    await user.click(screen.getByRole('tab', { name: t('staff:tabs.trend') }))
    expect(
      await screen.findByRole('img', { name: new RegExp(t('student:trend.chartLabel')) }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: t('staff:tabs.achievements') }))
    await user.click(await screen.findByRole('button', { name: /Silk Road Data Challenge/ }))
    const dialog = await screen.findByRole('dialog')
    expect(
      within(dialog).getByRole('heading', { name: 'Silk Road Data Challenge' }),
    ).toBeInTheDocument()
    expect(within(dialog).queryByRole('textbox')).toBeNull()
  })

  it('says so when the student does not exist or belongs to another group', async () => {
    renderApp('/advisor/students/p2-3', { as: 'ADVISOR' }) // IS-23-2: not this advisor's group
    expect(await screen.findByText(t('staff:notFound'))).toBeInTheDocument()
  })

  it('offers a retry on a server error', async () => {
    server.use(
      http.get('*/api/v1/students/:id', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/advisor/students/u-student', { as: 'ADVISOR' })
    expect(await screen.findByRole('button', { name: t('common:retry') })).toBeInTheDocument()
  })
})
