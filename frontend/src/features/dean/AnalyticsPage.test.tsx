import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

async function open() {
  const view = renderApp('/dean', { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('dean:analytics.title') })
  await screen.findByText(t('dean:analytics.groups.title'))
  return view
}

describe('dean analytics', () => {
  it('shows the totals of the faculty', async () => {
    await open()
    const main = within(screen.getByRole('main'))
    expect(main.getByText(t('dean:analytics.stats.students')).nextSibling).toHaveTextContent('40')
    expect(main.getByText(t('dean:analytics.stats.atRisk')).nextSibling).toHaveTextContent(/^\d+$/)
  })

  it('lists the groups with a mini risk bar and opens the students of a clicked group', async () => {
    const user = userEvent.setup()
    const { router } = await open()
    const row = screen.getAllByRole('row', { name: /IS-23-2/ })[0]!
    expect(within(row).getByRole('img', { name: /Низкий риск: \d+/ })).toBeInTheDocument()
    await user.click(row)
    expect(router.state.location.pathname).toBe('/dean/students')
    expect(router.state.location.search).toBe('?groupId=g-is-23-2')
  })

  it('draws the grade distribution and the achievements by type', async () => {
    await open()
    expect(
      screen.getByRole('img', {
        name: new RegExp(`${t('dean:analytics.distribution.title')}: A 6, A- 9`),
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('img', { name: new RegExp(t('dean:analytics.byType.title')) }),
    ).toBeInTheDocument()
  })

  it('lists the five best students and opens one', async () => {
    const user = userEvent.setup()
    const { router } = await open()
    const rows = within(
      screen.getByText(t('dean:analytics.top.title')).closest('div')!.parentElement!,
    )
      .getAllByRole('row')
      .slice(1)
    expect(rows).toHaveLength(5)
    await user.click(rows[0]!)
    expect(router.state.location.pathname).toMatch(/^\/dean\/students\//)
  })

  it('says so when there are no grades in the semester', async () => {
    server.use(
      http.get('*/api/v1/dean/analytics', () => {
        return HttpResponse.json({
          totals: { students: 0, avgGpa: null, atRisk: 0 },
          groups: [],
          gradeDistribution: [{ letter: 'A', count: 0 }],
          achievementsByType: [{ type: 'HACKATHON', count: 0 }],
          topStudents: [],
        })
      }),
    )
    await open()
    expect(await screen.findByText(t('dean:analytics.distribution.empty'))).toBeInTheDocument()
    expect(screen.getByText(t('dean:analytics.groups.empty'))).toBeInTheDocument()
  })

  it('offers a retry on a server error', async () => {
    server.use(
      http.get('*/api/v1/dean/analytics', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/dean', { as: 'DEAN' })
    expect(await screen.findByRole('button', { name: t('common:retry') })).toBeInTheDocument()
  })
})
