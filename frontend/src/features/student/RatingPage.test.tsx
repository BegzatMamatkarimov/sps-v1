import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openRating(path = '/student/rating') {
  const view = renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('student:rating.title') })
  await screen.findByText('Алия Нурпеисова')
  return view
}

const names = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((r) => within(r).getAllByRole('cell')[1]!.textContent)

const toggle = (name: string) => screen.getByRole('button', { name })
const myRow = () => screen.getByText('Айгерим Талгатовна Касымова').closest('tr')!

afterEach(() => server.events.removeAllListeners())

describe('rating page', () => {
  it('defaults to GPA only within the group: 20 rows', async () => {
    await openRating()
    expect(toggle(t('student:rating.modes.gpa'))).toHaveAttribute('aria-pressed', 'true')
    expect(toggle(t('student:rating.scopes.group'))).toHaveAttribute('aria-pressed', 'true')
    expect(names()).toHaveLength(20)
    expect(names().slice(0, 4)).toEqual([
      'Алия Нурпеисова',
      'Данияр Сейткалиев',
      'Мадина Искакова',
      'Арман Касенов',
    ])
  })

  it('toggling the mode changes the query and the order', async () => {
    const asked: string[] = []
    server.events.on('request:start', ({ request }) => {
      const url = new URL(request.url)
      if (url.pathname.endsWith('/student/rating'))
        asked.push(`${url.searchParams.get('mode')}/${url.searchParams.get('scope')}`)
    })
    const user = userEvent.setup()
    const { router } = await openRating()
    await user.click(toggle(t('student:rating.modes.gpa_plus')))
    // with the bonus for achievement points the 4th student overtakes the 2nd and 3rd
    await waitFor(() =>
      expect(names().slice(0, 3)).toEqual([
        'Алия Нурпеисова',
        'Арман Касенов',
        'Данияр Сейткалиев',
      ]),
    )
    expect(router.state.location.search).toBe('?mode=gpa_plus')
    expect(asked).toContain('gpa_plus/group')
  })

  it('toggling the scope to the course adds the group column and more rows', async () => {
    const user = userEvent.setup()
    const { router } = await openRating()
    expect(
      screen.queryByRole('columnheader', { name: t('student:rating.columns.group') }),
    ).toBeNull()
    await user.click(toggle(t('student:rating.scopes.course')))
    expect(
      await screen.findByRole('columnheader', { name: t('student:rating.columns.group') }),
    ).toBeInTheDocument()
    await waitFor(() => expect(screen.getAllByRole('row').length).toBeGreaterThan(21))
    expect(router.state.location.search).toBe('?scope=course')
    expect(screen.getAllByText('IS-23-2').length).toBeGreaterThan(0)
  })

  it('reads mode and scope from the URL and ignores unknown values', async () => {
    await openRating('/student/rating?mode=gpa_plus&scope=bogus')
    expect(toggle(t('student:rating.modes.gpa_plus'))).toHaveAttribute('aria-pressed', 'true')
    expect(toggle(t('student:rating.scopes.group'))).toHaveAttribute('aria-pressed', 'true')
  })

  it('highlights the own row with a "You" badge and the muted background', async () => {
    await openRating()
    const row = myRow()
    expect(row).toHaveClass('bg-muted')
    expect(within(row).getByText(t('student:rating.you'))).toBeInTheDocument()
    expect(within(screen.getAllByRole('row')[1]!).queryByText(t('student:rating.you'))).toBeNull()
  })

  it('shows the position card with the place and the gap to the next place', async () => {
    await openRating()
    const card = screen
      .getByText(t('student:rating.myPosition'))
      .closest('[data-slot="card"]') as HTMLElement
    expect(
      within(card).getByText(t('student:rating.place', { place: 17, of: 20 })),
    ).toBeInTheDocument()
    expect(within(card).getByText(t('student:rating.score', { value: '2.68' }))).toBeInTheDocument()
    // the next place up is 2.91
    expect(within(card).getByText(t('student:rating.gap', { value: '0.23' }))).toBeInTheDocument()
  })

  it('the first place has no gap', async () => {
    server.use(
      http.get('*/api/v1/student/rating', () => {
        const me = {
          rank: 1,
          studentId: 'me',
          fullName: 'Me',
          groupName: 'IS-23-1',
          gpa: 4,
          points: 0,
          score: 4,
          isMe: true,
        }
        return HttpResponse.json({ items: [me], me })
      }),
    )
    renderApp('/student/rating', { as: 'STUDENT' })
    expect(await screen.findByText(t('student:rating.first'))).toBeInTheDocument()
  })

  it('places 1 to 3 get a medal, others do not; rows are plain text, not links', async () => {
    await openRating()
    const rows = screen.getAllByRole('row').slice(1)
    for (const i of [0, 1, 2]) expect(rows[i]!.querySelector('[data-medal]')).not.toBeNull()
    expect(rows[3]!.querySelector('[data-medal]')).toBeNull()
    expect(within(screen.getByRole('table')).queryAllByRole('link')).toHaveLength(0)
  })

  it('the caption explains the formula of the selected mode', async () => {
    const user = userEvent.setup()
    await openRating()
    expect(screen.getByText(t('student:rating.formula.gpa'))).toBeInTheDocument()
    await user.click(toggle(t('student:rating.modes.gpa_plus')))
    expect(await screen.findByText(t('student:rating.formula.gpa_plus'))).toBeInTheDocument()
  })

  it('shows the error state', async () => {
    server.use(
      http.get('*/api/v1/student/rating', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/student/rating', { as: 'STUDENT' })
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:loadFailed'))
  })
})
