import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { server } from '@/mocks/server'
import { i18n } from '@/i18n'
import { notificationsDb } from '@/mocks/notifications'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

const bell = (count?: number) =>
  screen.findByRole('button', {
    name:
      count === undefined ? t('notifications:bell') : t('notifications:bellWithCount', { count }),
  })

describe('notification bell', () => {
  it('shows the unread count on the bell', async () => {
    renderApp('/student', { as: 'STUDENT' })
    expect(await bell(2)).toHaveTextContent('2')
  })

  it('has no badge when everything is read', async () => {
    notificationsDb.markAll('STUDENT')
    renderApp('/student', { as: 'STUDENT' })
    const b = await bell()
    expect(b).not.toHaveTextContent(/\d/)
  })

  it('lists the notices as text built from kind and payload, newest first', async () => {
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    await user.click(await bell(2))
    const popover = await screen.findByRole('dialog')
    const texts = (await within(popover).findAllByRole('button', { name: /./ }))
      .map((b) => b.textContent ?? '')
      .filter((x) => !x.includes(t('notifications:markAll')))
    expect(texts[0]).toContain(
      t('notifications:kinds.EVENT_CREATED', { title: 'Autumn Hackathon' }),
    )
    expect(texts[1]).toContain(
      t('notifications:kinds.ACHIEVEMENT_REVIEWED.APPROVED', { title: 'Hackathon winner' }),
    )
    expect(texts[2]).toContain(
      t('notifications:kinds.RISK_CHANGED.own', {
        from: t('enums:risk.MEDIUM'),
        to: t('enums:risk.LOW'),
      }),
    )
  })

  it('opening a notice marks it read, closes the popover and goes to its page', async () => {
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    await user.click(await bell(2))
    await user.click(await screen.findByRole('button', { name: /Autumn Hackathon/ }))
    await screen.findByRole('heading', { name: t('events:catalog.title'), level: 1 })
    await bell(1)
    expect(notificationsDb.list('STUDENT').find((n) => n.id === 'n-3')?.readAt).not.toBeNull()
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('"Mark all read" clears the badge', async () => {
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    await user.click(await bell(2))
    await user.click(await screen.findByRole('button', { name: t('notifications:markAll') }))
    await waitFor(() => expect(notificationsDb.unread('STUDENT')).toBe(0))
    await bell()
  })

  it('an advisor reads a risk change about a student of the group', async () => {
    const user = userEvent.setup()
    renderApp('/advisor', { as: 'ADVISOR' })
    await user.click(await bell(1))
    const text = t('notifications:kinds.RISK_CHANGED.other', {
      name: 'Demo Student',
      from: t('enums:risk.LOW'),
      to: t('enums:risk.HIGH'),
    })
    expect(await screen.findByText(text)).toBeInTheDocument()
  })

  it('the empty state of a role without notices', async () => {
    const user = userEvent.setup()
    renderApp('/dean', { as: 'DEAN' })
    await user.click(await bell())
    expect(await screen.findByText(t('notifications:empty'))).toBeInTheDocument()
  })
})

describe('notifications page', () => {
  it('lists all notices and pages them', async () => {
    for (let i = 0; i < 25; i++) {
      notificationsDb.list('STUDENT').push({
        id: `x-${i}`,
        kind: 'EVENT_CREATED',
        payload: { eventId: 'e', title: `Extra ${i}` },
        readAt: null,
        createdAt: new Date(2026, 0, 1, 0, i).toISOString(),
      })
    }
    const user = userEvent.setup()
    renderApp('/notifications', { as: 'STUDENT' })
    await screen.findByRole('heading', { name: t('notifications:title'), level: 1 })
    await screen.findByText(/Autumn Hackathon/)
    expect(
      screen.getByText(t('common:table.rangeOf', { from: 1, to: 20, total: 28 })),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('common:table.next') }))
    expect(
      await screen.findByText(t('common:table.rangeOf', { from: 21, to: 28, total: 28 })),
    ).toBeInTheDocument()
  })

  it('shows the empty state', async () => {
    renderApp('/notifications', { as: 'TEACHER' })
    expect(await screen.findByText(t('notifications:empty'))).toBeInTheDocument()
    expect(screen.getByText(t('notifications:emptyHint'))).toBeInTheDocument()
  })

  it('a malformed payload still gives a readable line', async () => {
    notificationsDb.list('TEACHER').push({
      id: 'bad',
      kind: 'EVENT_CREATED',
      payload: null,
      readAt: null,
      createdAt: new Date().toISOString(),
    })
    renderApp('/notifications', { as: 'TEACHER' })
    expect(
      await screen.findByText(
        new RegExp(t('notifications:kinds.EVENT_CREATED', { title: '' }).trim()),
      ),
    ).toBeInTheDocument()
  })
})

describe('notification bell: freshness and failures', () => {
  it('names the popover and shows notices that arrived after the page loaded', async () => {
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    await bell(2)
    // a notice arrives while the page is open; the count is polled, the list is read when the popover opens
    notificationsDb.list('STUDENT').unshift({
      id: 'late',
      kind: 'EVENT_CREATED',
      payload: { eventId: 'e-9', title: 'Late Event' },
      readAt: null,
      createdAt: new Date().toISOString(),
    })
    await user.click(await bell(2))
    const popover = await screen.findByRole('dialog', { name: t('notifications:title') })
    expect(await within(popover).findByText(/Late Event/)).toBeInTheDocument()
  })

  it('a failed list shows a message inside the popover', async () => {
    server.use(
      http.get('*/api/v1/notifications', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    const user = userEvent.setup()
    renderApp('/student', { as: 'STUDENT' })
    await user.click(await bell(2))
    expect(await screen.findByText(t('notifications:loadFailed'))).toBeInTheDocument()
  })

  it('a failed "mark all" says so and keeps the badge', async () => {
    server.use(
      http.post('*/api/v1/notifications/read-all', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    const user = userEvent.setup()
    renderApp('/notifications', { as: 'STUDENT' })
    await screen.findByText(/Autumn Hackathon/)
    await user.click(screen.getByRole('button', { name: t('notifications:markAll') }))
    expect(await screen.findByText(t('errors:codes.internal'))).toBeInTheDocument()
    expect(notificationsDb.unread('STUDENT')).toBe(2)
  })

  it('the page has an error state with a retry', async () => {
    let fail = true
    server.use(
      http.get('*/api/v1/notifications', ({ request }) => {
        if (fail)
          return HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
        void request
        return HttpResponse.json({ items: [], total: 0 })
      }),
    )
    const user = userEvent.setup()
    renderApp('/notifications', { as: 'STUDENT' })
    const retry = await screen.findByRole('button', { name: t('common:retry') })
    fail = false
    await user.click(retry)
    expect(await screen.findByText(t('notifications:empty'))).toBeInTheDocument()
  })
})
