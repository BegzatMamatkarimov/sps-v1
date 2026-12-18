import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function open(id: string, title: string) {
  const view = renderApp(`/student/achievements/${id}`, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: title })
  return view
}

const card = (title: string) =>
  screen.getByRole('heading', { name: title }).closest('[data-slot="card"]') as HTMLElement

describe('achievement detail: approved hackathon', () => {
  const openApproved = () => open('ach-golden-hackathon', 'Silk Road Data Challenge')

  it('shows the four cards with the data', async () => {
    await openApproved()
    const details = card(t('achievements:detail.details'))
    expect(within(details).getByText(t('enums:achievementType.HACKATHON'))).toBeInTheDocument()
    expect(within(details).getByText(t('enums:achievementLevel.WINNER'))).toBeInTheDocument()
    expect(within(details).getByText('30')).toBeInTheDocument() // approved: points are shown

    const hackathon = card(t('achievements:detail.hackathon.title'))
    expect(within(hackathon).getByText('Byte Steppe')).toBeInTheDocument()
    expect(within(hackathon).getByText('Данияр Сейткалиев')).toBeInTheDocument() // a member chip
    expect(within(hackathon).getByText('SmartCampus Navigator')).toBeInTheDocument()
    const github = within(hackathon).getByRole('link', {
      name: t('achievements:detail.hackathon.github'),
    })
    expect(github).toHaveAttribute('href', 'https://github.com/byte-steppe/smartcampus-navigator')
    expect(github).toHaveAttribute('target', '_blank')
    expect(
      within(hackathon).getByRole('link', { name: t('achievements:detail.hackathon.demo') }),
    ).toHaveAttribute('target', '_blank')

    const proof = card(t('achievements:detail.proof.title'))
    expect(within(proof).getByText('diploma.pdf')).toBeInTheDocument()
    expect(
      within(proof).getByRole('link', { name: t('achievements:detail.proof.view') }),
    ).toHaveAttribute('href', '/api/v1/uploads/file-1')

    const review = card(t('achievements:detail.review.title'))
    expect(within(review).getByText(t('achievements:detail.review.approved'))).toBeInTheDocument()
    expect(within(review).getByText('Гульнара Сериковна Абдрахманова')).toBeInTheDocument()
    expect(within(review).getByText('Подтверждено, диплом проверен.')).toBeInTheDocument()
  })

  it('hides the edit and delete actions once approved', async () => {
    await openApproved()
    expect(screen.queryByRole('link', { name: t('achievements:edit') })).toBeNull()
    expect(screen.queryByRole('button', { name: t('achievements:delete') })).toBeNull()
  })

  it('links the catalog event', async () => {
    await openApproved()
    expect(
      await within(card(t('achievements:detail.details'))).findByText('Silk Road Data Challenge'),
    ).toBeInTheDocument()
  })

  it('has a back link to the list', async () => {
    await openApproved()
    expect(screen.getByRole('link', { name: t('achievements:detail.back') })).toHaveAttribute(
      'href',
      '/student/achievements',
    )
  })
})

describe('achievement detail: pending', () => {
  const openPending = () => open('ach-golden-cert', 'Certificate: PostgreSQL Fundamentals')

  it('shows the actions, no points and no review card', async () => {
    await openPending()
    expect(screen.getByRole('link', { name: t('achievements:edit') })).toHaveAttribute(
      'href',
      '/student/achievements/ach-golden-cert/edit',
    )
    expect(screen.getByRole('button', { name: t('achievements:delete') })).toBeInTheDocument()
    expect(
      screen.queryByRole('heading', { name: t('achievements:detail.review.title') }),
    ).toBeNull() // not reviewed yet
    expect(screen.queryByText(t('achievements:detail.fields.points'))).toBeNull()
    expect(
      screen.queryByRole('heading', { name: t('achievements:detail.hackathon.title') }),
    ).toBeNull() // not a hackathon
    expect(
      within(card(t('achievements:detail.proof.title'))).getByText(
        t('achievements:detail.proof.none'),
      ),
    ).toBeInTheDocument()
  })

  it('deletes after a confirmation and returns to the list', async () => {
    const user = userEvent.setup()
    const { router } = await openPending()
    await user.click(screen.getByRole('button', { name: t('achievements:delete') }))
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: t('achievements:deleteConfirm.confirm'),
      }),
    )
    await waitFor(() => expect(router.state.location.pathname).toBe('/student/achievements'))
    expect(await screen.findByText(t('achievements:deleted'))).toBeInTheDocument()
  })
})

describe('achievement detail: rejected', () => {
  it('shows the review card with the comment and keeps the actions', async () => {
    server.use(
      http.get('*/api/v1/achievements/:id', () =>
        HttpResponse.json({
          id: 'r1',
          studentId: 'u-student',
          type: 'SPORT',
          title: 'Rejected one',
          date: '2026-09-01',
          level: 'WINNER',
          status: 'REJECTED',
          points: 0,
          reviewComment: 'Нет диплома',
          reviewerName: 'Эдвайзер',
          reviewedAt: '2026-09-05T10:00:00Z',
          createdAt: '2026-09-02T00:00:00Z',
        }),
      ),
    )
    await open('r1', 'Rejected one')
    const review = card(t('achievements:detail.review.title'))
    expect(within(review).getByText(t('achievements:detail.review.rejected'))).toBeInTheDocument()
    expect(within(review).getByText('Нет диплома')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: t('achievements:edit') })).toBeInTheDocument()
  })
})

describe('achievement detail: errors', () => {
  it("another student's id is a 404 error state, not a crash", async () => {
    renderApp('/student/achievements/ach-p1', { as: 'STUDENT' })
    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })

  it('the edit form of an approved achievement redirects to its detail page', async () => {
    const { router } = renderApp('/student/achievements/ach-golden-hackathon/edit', {
      as: 'STUDENT',
    })
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/student/achievements/ach-golden-hackathon'),
    )
  })
})
