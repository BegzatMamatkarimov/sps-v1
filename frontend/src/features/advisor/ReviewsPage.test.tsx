import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it } from 'vitest'
import type { ReviewInput } from '@/api/advisor.types'
import { i18n } from '@/i18n'
import { mockPointsTable } from '@/mocks/handlers/advisor'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => server.events.removeAllListeners())

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openReviews(path = '/advisor/reviews') {
  const view = renderApp(path, { as: 'ADVISOR' })
  await screen.findByRole('heading', { name: t('advisor:reviews.title') })
  return view
}

const rows = () => screen.getAllByRole('row').slice(1)
const studentNames = () => rows().map((r) => within(r).getAllByRole('cell')[0]!.textContent)
const tab = (status: string, suffix = '') =>
  screen.getByRole('button', { name: `${t(`advisor:reviews.tabs.${status}`)}${suffix}` })

async function openDialogOf(user: ReturnType<typeof userEvent.setup>, student: string) {
  await user.click((await screen.findByText(student)).closest('tr')!)
  return screen.findByRole('dialog')
}

describe('reviews page', () => {
  it('lists the pending achievements of the group, oldest first, with a count on the tab', async () => {
    await openReviews()
    await screen.findByText('Мадина Искакова')
    expect(studentNames()).toEqual([
      'Мадина Искакова',
      'Данияр Сейткалиев',
      'Айгерим Талгатовна Касымова',
    ])
    expect(tab('PENDING', ' 3')).toHaveAttribute('aria-pressed', 'true')
  })

  it('the other tabs show the decided ones', async () => {
    const user = userEvent.setup()
    await openReviews()
    await user.click(tab('APPROVED'))
    expect(await screen.findByText('Silk Road Data Challenge')).toBeInTheDocument()
    await user.click(tab('REJECTED'))
    expect(await screen.findByText('University chess tournament')).toBeInTheDocument()
  })

  it('the sidebar shows the number of pending reviews on the Reviews item', async () => {
    await openReviews()
    const nav = screen.getByRole('navigation', { name: t('nav:main') })
    const link = within(nav).getByRole('link', { name: new RegExp(t('nav:reviews')) })
    await waitFor(() => expect(link).toHaveTextContent('3'))
  })

  it('shows the empty state when everything is reviewed', async () => {
    server.use(
      http.get('*/api/v1/advisor/reviews', () =>
        HttpResponse.json({ items: [], total: 0, points: mockPointsTable }),
      ),
    )
    await openReviews()
    expect(await screen.findByText(t('advisor:reviews.emptyPending'))).toBeInTheDocument()
  })

  it('shows an error state with retry', async () => {
    server.use(
      http.get('*/api/v1/advisor/reviews', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    await openReviews()
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:loadFailed'))
  })
})

describe('review dialog', () => {
  it('shows the achievement, the level of the student and the points of that level', async () => {
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    expect(within(dialog).getByText(/University programming olympiad/)).toBeInTheDocument()
    expect(
      within(dialog).getByRole('combobox', { name: t('advisor:reviews.dialog.level') }),
    ).toHaveTextContent(t('enums:achievementLevel.PRIZE'))
    expect(within(dialog).getByTestId('points-line')).toHaveTextContent(
      t('advisor:reviews.dialog.points', { points: 20 }),
    )
  })

  it('the points line follows the level', async () => {
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    for (const [level, points] of [
      ['WINNER', 30],
      ['PARTICIPANT', 5],
      ['FINALIST', 10],
    ] as const) {
      await user.click(
        within(dialog).getByRole('combobox', { name: t('advisor:reviews.dialog.level') }),
      )
      await user.click(
        await screen.findByRole('option', { name: t(`enums:achievementLevel.${level}`) }),
      )
      expect(within(dialog).getByTestId('points-line')).toHaveTextContent(
        t('advisor:reviews.dialog.points', { points }),
      )
    }
  })

  it('rejecting needs a comment: an inline error, no request', async () => {
    let called = false
    server.events.on('request:start', ({ request }) => {
      if (request.url.endsWith('/review')) called = true
    })
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    await user.click(
      within(dialog).getByRole('button', { name: t('advisor:reviews.dialog.reject') }),
    )
    expect(await within(dialog).findByText(t('errors:fields.required'))).toBeInTheDocument()
    expect(called).toBe(false)
  })

  it('approves with the corrected level; the row leaves Pending and the counters update', async () => {
    let sent: ReviewInput | undefined
    server.events.on('request:start', async ({ request }) => {
      if (request.url.endsWith('/review')) sent = (await request.clone().json()) as ReviewInput
    })
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    await user.click(
      within(dialog).getByRole('combobox', { name: t('advisor:reviews.dialog.level') }),
    )
    await user.click(
      await screen.findByRole('option', { name: t(`enums:achievementLevel.WINNER`) }),
    )
    await user.click(
      within(dialog).getByRole('button', { name: t('advisor:reviews.dialog.approve') }),
    )
    expect(await screen.findByText(t('advisor:reviews.approved'))).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    await waitFor(() => expect(screen.queryByText('Данияр Сейткалиев')).toBeNull())
    expect(sent).toMatchObject({ decision: 'APPROVE', level: 'WINNER' })
    expect(tab('PENDING', ' 2')).toBeInTheDocument()
    // it is now in the Approved tab with the points of the corrected level
    await user.click(tab('APPROVED'))
    expect(await screen.findByText('University programming olympiad')).toBeInTheDocument()
  })

  it('rejects with the comment', async () => {
    let sent: ReviewInput | undefined
    server.events.on('request:start', async ({ request }) => {
      if (request.url.endsWith('/review')) sent = (await request.clone().json()) as ReviewInput
    })
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Мадина Искакова')
    await user.type(
      within(dialog).getByRole('textbox', { name: t('advisor:reviews.dialog.comment') }),
      '  Нет файла  ',
    )
    await user.click(
      within(dialog).getByRole('button', { name: t('advisor:reviews.dialog.reject') }),
    )
    expect(await screen.findByText(t('advisor:reviews.rejected'))).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByText('Мадина Искакова')).toBeNull())
    expect(sent).toEqual({ decision: 'REJECT', comment: 'Нет файла' })
  })

  it('cancel closes the dialog without a decision', async () => {
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    await user.click(within(dialog).getByRole('button', { name: t('common:cancel') }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.getByText('Данияр Сейткалиев')).toBeInTheDocument()
  })

  it('a decided achievement opens read-only: the review card, no decision buttons', async () => {
    const user = userEvent.setup()
    await openReviews('/advisor/reviews?status=REJECTED')
    const dialog = await openDialogOf(user, 'Арман Касенов')
    expect(within(dialog).getByText(/Нет подтверждающего документа/)).toBeInTheDocument()
    expect(
      within(dialog).queryByRole('button', { name: t('advisor:reviews.dialog.approve') }),
    ).toBeNull()
    expect(within(dialog).queryByRole('combobox')).toBeNull()
    expect(
      within(dialog).getByRole('button', { name: t('advisor:reviews.dialog.close') }),
    ).toBeInTheDocument()
  })

  it('a conflict (already reviewed by someone else) is reported', async () => {
    server.use(
      http.post('*/api/v1/achievements/:id/review', () =>
        HttpResponse.json({ error: { code: 'conflict', message: 'x' } }, { status: 409 }),
      ),
    )
    const user = userEvent.setup()
    await openReviews()
    const dialog = await openDialogOf(user, 'Данияр Сейткалиев')
    await user.click(
      within(dialog).getByRole('button', { name: t('advisor:reviews.dialog.approve') }),
    )
    expect(await screen.findByText(t('errors:codes.conflict'))).toBeInTheDocument()
  })
})

describe('access', () => {
  it('a student gets the 403 page', async () => {
    renderApp('/advisor/reviews', { as: 'STUDENT' })
    expect(
      await screen.findByRole('heading', { name: t('errors:page403.title') }),
    ).toBeInTheDocument()
  })
})
