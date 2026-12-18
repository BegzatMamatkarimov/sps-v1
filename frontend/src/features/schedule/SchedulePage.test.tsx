import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { server } from '@/mocks/server'
import { i18n } from '@/i18n'
import { scheduleDb } from '@/mocks/schedule'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

afterEach(() => vi.useRealTimers())

// 2026-11-18 is a Wednesday; only Date is faked so timers and promises keep working.
const wednesday = () => vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-11-18T10:00:00') })

describe('student schedule', () => {
  it('shows the lessons of the week with the teacher and the room, and marks today', async () => {
    wednesday()
    renderApp('/schedule', { as: 'STUDENT' })
    await screen.findByRole('heading', { name: t('schedule:title'), level: 1 })
    const monday = (await screen.findByRole('heading', { name: t('schedule:weekdays.1') })).closest(
      'section',
    )!
    expect(within(monday).getByText('09:00–10:30')).toBeInTheDocument()
    expect(within(monday).getByText('A-101')).toBeInTheDocument()
    expect(within(monday).getByText('Algorithms and Data Structures')).toBeInTheDocument()
    // the group is theirs, so the card names the teacher, not the group
    expect(within(monday).queryByText('IS-23-1')).toBeNull()
    const wed = screen.getByRole('heading', { name: t('schedule:weekdays.3') }).closest('section')!
    expect(wed).toHaveAttribute('aria-current', 'date')
    expect(within(wed).getByText(t('schedule:today'))).toBeInTheDocument()
    expect(monday).not.toHaveAttribute('aria-current')
    // another group's lesson is not shown
    expect(screen.queryByText('B-204')).toBeNull()
  })

  it('moves between weeks and back', async () => {
    wednesday()
    const user = userEvent.setup()
    renderApp('/schedule', { as: 'STUDENT' })
    await screen.findByText('09:00–10:30')
    const range = (from: string, to: string) => t('schedule:week', { from, to })
    expect(screen.getByText(range('16.11.2026', '21.11.2026'))).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('schedule:nextWeek') }))
    expect(await screen.findByText(range('23.11.2026', '28.11.2026'))).toBeInTheDocument()
    // the same pattern repeats, and today is not in this week
    await screen.findByText('09:00–10:30')
    expect(document.querySelector('[aria-current="date"]')).toBeNull()
    await user.click(screen.getByRole('button', { name: t('schedule:thisWeek') }))
    expect(await screen.findByText(range('16.11.2026', '21.11.2026'))).toBeInTheDocument()
  })

  it('shows the empty state when the dean has not set a schedule', async () => {
    for (const s of [...scheduleDb.all()]) scheduleDb.remove(s.id)
    renderApp('/schedule', { as: 'STUDENT' })
    expect(await screen.findByText(t('schedule:empty.title'))).toBeInTheDocument()
    expect(screen.getByText(t('schedule:empty.student'))).toBeInTheDocument()
  })
})

describe('teacher schedule', () => {
  it('lists the own lessons of every group and names the group', async () => {
    renderApp('/schedule', { as: 'TEACHER' })
    await screen.findByText('B-204')
    expect(screen.getAllByText('IS-23-2')).toHaveLength(1)
    expect(screen.getAllByText('IS-23-1').length).toBeGreaterThan(0)
  })
})

describe('schedule access', () => {
  it.each(['ADVISOR', 'DEAN'] as const)('%s has no personal schedule page', async (role) => {
    renderApp('/schedule', { as: role })
    expect(await screen.findByText(t('errors:page403.title'))).toBeInTheDocument()
  })
})

describe('schedule failures', () => {
  it('shows an error state with a retry', async () => {
    let fail = true
    server.use(
      http.get('*/api/v1/schedule/me', ({ request }) => {
        if (fail)
          return HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
        return HttpResponse.json(
          { weekStart: '2026-11-16', items: [] },
          { headers: { 'x-url': request.url } },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp('/schedule', { as: 'STUDENT' })
    const retry = await screen.findByRole('button', { name: t('common:retry') })
    fail = false
    await user.click(retry)
    expect(await screen.findByText(t('schedule:empty.title'))).toBeInTheDocument()
  })
})
