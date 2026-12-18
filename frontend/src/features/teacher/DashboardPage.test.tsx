import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

async function open() {
  const view = renderApp('/teacher', { as: 'TEACHER' })
  await screen.findByRole('heading', { name: t('teacher:dashboard.title') })
  return view
}

describe('teacher dashboard', () => {
  it('shows the totals and a card per subject', async () => {
    await open()
    const cards = await screen.findAllByRole('link', { name: /IS-23-/ })
    expect(cards).toHaveLength(3)
    expect(within(cards[0]!).getByText('Operating Systems')).toBeInTheDocument()
    // 8 + 8 + 6 students
    expect(screen.getByText(t('teacher:stats.students')).nextSibling).toHaveTextContent('22')
  })

  it('a card leads to the offering page', async () => {
    const user = userEvent.setup()
    const { router } = await open()
    await user.click(await screen.findByRole('link', { name: /Operating Systems/ }))
    expect(router.state.location.pathname).toBe('/teacher/offerings/off-os')
  })

  it('lists the students at risk with the reasons in plain words, highest risk first', async () => {
    await open()
    await screen.findAllByText(/Discrete Mathematics/)
    const body = screen.getAllByRole('row').slice(1)
    expect(body).toHaveLength(3) // distinct students: one is in two offerings and counted once
    expect(
      within(body[0]!).getByText(t('student:risk.reasons.LOW_ATTENDANCE'), { exact: false }),
    ).toBeInTheDocument()
  })

  it('shows an empty state without offerings and a calm table without risks', async () => {
    server.use(
      http.get('*/api/v1/teacher/offerings', () => HttpResponse.json({ items: [] })),
      http.get('*/api/v1/teacher/at-risk', () => HttpResponse.json({ items: [] })),
    )
    await open()
    expect(await screen.findByText(t('teacher:empty.title'))).toBeInTheDocument()
    expect(await screen.findByText(t('teacher:dashboard.noRisk'))).toBeInTheDocument()
  })

  it('offers a retry when the subjects cannot be loaded', async () => {
    server.use(
      http.get('*/api/v1/teacher/offerings', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    await open()
    await waitFor(() =>
      expect(screen.getAllByRole('button', { name: t('common:retry') })).not.toHaveLength(0),
    )
  })
})
