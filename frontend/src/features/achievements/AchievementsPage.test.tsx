import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openList(path = '/student/achievements') {
  const view = renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('achievements:title') })
  await screen.findByText('Silk Road Data Challenge')
  return view
}

const tab = (status: string, count: number) =>
  screen.getByRole('button', { name: `${t(`achievements:tabs.${status}`)} ${count}` })
const cards = () => within(screen.getByRole('main')).getAllByRole('listitem')

describe('achievements list', () => {
  it('shows the own achievements newest first, with counts on the tabs', async () => {
    await openList()
    expect(cards()).toHaveLength(2)
    expect(
      within(cards()[0]!).getByText('Certificate: PostgreSQL Fundamentals'),
    ).toBeInTheDocument()
    expect(tab('ALL', 2)).toHaveAttribute('aria-pressed', 'true')
    tab('PENDING', 1)
    tab('APPROVED', 1)
    tab('REJECTED', 0)
  })

  it('the tabs filter the list and keep the filter in the URL', async () => {
    const user = userEvent.setup()
    const { router } = await openList()
    await user.click(tab('APPROVED', 1))
    expect(cards()).toHaveLength(1)
    expect(screen.getByText('Silk Road Data Challenge')).toBeInTheDocument()
    expect(router.state.location.search).toBe('?status=APPROVED')
    await user.click(tab('PENDING', 1))
    expect(screen.queryByText('Silk Road Data Challenge')).toBeNull()
    await user.click(tab('REJECTED', 0))
    expect(await screen.findByText(t('achievements:emptyFiltered.title'))).toBeInTheDocument()
    await user.click(tab('ALL', 2))
    expect(router.state.location.search).toBe('')
  })

  it('the type filter narrows the list and the counts', async () => {
    const user = userEvent.setup()
    const { router } = await openList()
    await user.click(screen.getByRole('combobox', { name: t('achievements:typeFilter') }))
    await user.click(
      await screen.findByRole('option', { name: t('enums:achievementType.HACKATHON') }),
    )
    expect(cards()).toHaveLength(1)
    expect(router.state.location.search).toBe('?type=HACKATHON')
    tab('ALL', 1)
    tab('PENDING', 0)
  })

  it('reads the filters from the URL', async () => {
    renderApp('/student/achievements?status=PENDING', { as: 'STUDENT' })
    expect(await screen.findByText('Certificate: PostgreSQL Fundamentals')).toBeInTheDocument()
    expect(screen.queryByText('Silk Road Data Challenge')).toBeNull()
  })

  it('shows the points of approved achievements and the total', async () => {
    await openList()
    const approved = cards()[1]!
    expect(within(approved).getByText(t('achievements:points', { points: 30 }))).toBeInTheDocument()
    expect(within(cards()[0]!).queryByText(/баллов/)).toBeNull() // pending: no points yet
    const summary = screen.getByText(t('achievements:summary')).parentElement!
    expect(within(summary).getByText('30')).toBeInTheDocument()
  })

  it('a hackathon card shows the project name and a GitHub link', async () => {
    await openList()
    const card = cards()[1]!
    expect(within(card).getByText('SmartCampus Navigator')).toBeInTheDocument()
    expect(within(card).getByRole('link', { name: t('achievements:projectLink') })).toHaveAttribute(
      'href',
      'https://github.com/byte-steppe/smartcampus-navigator',
    )
  })

  it('a rejected card shows the comment of the advisor', async () => {
    server.use(
      http.get('*/api/v1/achievements', () =>
        HttpResponse.json({
          total: 1,
          items: [
            {
              id: 'r1',
              studentId: 'u-student',
              type: 'SPORT',
              title: 'Rejected one',
              date: '2026-09-01',
              level: 'WINNER',
              status: 'REJECTED',
              points: 0,
              reviewComment: 'Нет диплома',
              createdAt: '2026-09-02T00:00:00Z',
            },
          ],
        }),
      ),
    )
    renderApp('/student/achievements', { as: 'STUDENT' })
    expect(
      await screen.findByText(t('achievements:rejectedComment', { comment: 'Нет диплома' })),
    ).toBeInTheDocument()
  })

  it('only pending and rejected cards have a menu; the delete asks for confirmation first', async () => {
    const user = userEvent.setup()
    await openList()
    expect(
      within(cards()[1]!).queryByRole('button', { name: t('achievements:actions') }),
    ).toBeNull() // approved
    const pending = cards()[0]!
    await user.click(within(pending).getByRole('button', { name: t('achievements:actions') }))
    expect(await screen.findByRole('menuitem', { name: t('achievements:edit') })).toHaveAttribute(
      'href',
      '/student/achievements/ach-golden-cert/edit',
    )
    await user.click(screen.getByRole('menuitem', { name: t('achievements:delete') }))

    // cancel: nothing is deleted
    const dialog = await screen.findByRole('alertdialog')
    await user.click(within(dialog).getByRole('button', { name: t('common:cancel') }))
    expect(cards()).toHaveLength(2)

    // confirm: the item disappears and a toast says so
    await user.click(within(pending).getByRole('button', { name: t('achievements:actions') }))
    await user.click(await screen.findByRole('menuitem', { name: t('achievements:delete') }))
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: t('achievements:deleteConfirm.confirm'),
      }),
    )
    await waitFor(() => expect(cards()).toHaveLength(1))
    expect(await screen.findByText(t('achievements:deleted'))).toBeInTheDocument()
  })

  it('shows the empty state with the add button when there are none', async () => {
    server.use(http.get('*/api/v1/achievements', () => HttpResponse.json({ items: [], total: 0 })))
    renderApp('/student/achievements', { as: 'STUDENT' })
    expect(await screen.findByText(t('achievements:empty.title'))).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: t('achievements:add') })).toHaveLength(2) // header and empty state
  })

  it('shows an error state with retry', async () => {
    server.use(
      http.get('*/api/v1/achievements', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/student/achievements', { as: 'STUDENT' })
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:loadFailed'))
  })
})
