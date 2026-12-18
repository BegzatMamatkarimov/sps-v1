import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { goldenStudentSummary } from '@/mocks/data'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

/** The page content, without the sidebar (its labels repeat some card labels). */
const page = () => within(screen.getByRole('main'))
const card = (label: string) => page().getByText(label).closest('a')!

async function openDashboard() {
  const view = renderApp('/student', { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('student:dashboard.greeting', { name: 'Айгерим' }) })
  return view
}

const bannerTitle = (level: 'MEDIUM' | 'HIGH') =>
  t('student:risk.banner', { level: t(`student:risk.levels.${level}`) })

describe('risk banner', () => {
  it('is shown for MEDIUM with the reasons in plain words', async () => {
    await openDashboard()
    const banner = await screen.findByRole('region', { name: bannerTitle('MEDIUM') })
    expect(
      within(banner).getByText(t('student:risk.reasons.ATTENDANCE_WARNING')),
    ).toBeInTheDocument()
    expect(
      within(banner).getByText(t('student:risk.reasons.DEBT', { subject: 'Discrete Mathematics' })),
    ).toBeInTheDocument()
    // the reason codes themselves are never shown
    expect(within(banner).queryByText(/ATTENDANCE_WARNING|DEBT:/)).toBeNull()
  })

  it('has a button to ask the assistant with a prefilled question', async () => {
    await openDashboard()
    const link = await screen.findByRole('link', { name: t('student:risk.ask') })
    expect(link.getAttribute('href')).toBe(
      `/assistant?q=${encodeURIComponent(t('student:risk.question'))}`,
    )
  })

  it('is hidden for LOW', async () => {
    server.use(
      http.get('*/api/v1/student/summary', () =>
        HttpResponse.json({
          ...goldenStudentSummary,
          risk: { level: 'LOW', score: 0, reasons: [] },
        }),
      ),
    )
    await openDashboard()
    await screen.findByText(t('student:stats.points'))
    expect(screen.queryByRole('region', { name: bannerTitle('MEDIUM') })).toBeNull()
    expect(screen.queryByRole('region', { name: bannerTitle('HIGH') })).toBeNull()
  })

  it('is shown for HIGH', async () => {
    server.use(
      http.get('*/api/v1/student/summary', () =>
        HttpResponse.json({
          ...goldenStudentSummary,
          risk: {
            level: 'HIGH',
            score: 5,
            reasons: ['LOW_GPA', 'LOW_ATTENDANCE', 'DEBT:Databases'],
          },
        }),
      ),
    )
    await openDashboard()
    const banner = await screen.findByRole('region', { name: bannerTitle('HIGH') })
    expect(within(banner).getByText(t('student:risk.reasons.LOW_GPA'))).toBeInTheDocument()
    expect(within(banner).getByText(t('student:risk.reasons.LOW_ATTENDANCE'))).toBeInTheDocument()
  })
})

describe('stat grid', () => {
  it('shows GPA, attendance, rating place and points, formatted', async () => {
    await openDashboard()
    const gpa = (await screen.findByText(t('student:stats.gpa'), { selector: 'a *' })).closest('a')!
    expect(within(gpa).getByText('2.68')).toBeInTheDocument()
    expect(within(gpa).getByText(t('student:stats.gpaSub', { value: '—' }))).toBeInTheDocument() // no completed semester yet
    expect(gpa).toHaveAttribute('href', '/student/grades')

    const attendance = card(t('student:stats.attendance'))
    expect(within(attendance).getByText('79%')).toBeInTheDocument()

    const rating = card(t('student:stats.rating'))
    expect(
      within(rating).getByText(t('student:stats.ratingPlace', { place: 17, of: 20 })),
    ).toBeInTheDocument()

    const points = card(t('student:stats.points'))
    expect(within(points).getByText('30')).toBeInTheDocument()
    expect(within(points).getByText(t('student:stats.pointsSub', { count: 1 }))).toBeInTheDocument()
    expect(points).toHaveAttribute('href', '/student/achievements')
  })

  it('shows dashes when the student has nothing yet', async () => {
    server.use(
      http.get('*/api/v1/student/summary', () =>
        HttpResponse.json({
          gpa: null,
          creditsEarned: 0,
          rank: { gpa: { place: 1, of: 1 }, gpaPlus: { place: 1, of: 1 } },
          risk: { level: 'LOW', score: 0, reasons: [] },
          achievements: { approved: 0, pending: 0, points: 0 },
        }),
      ),
    )
    await openDashboard()
    const gpa = (await screen.findByText(t('student:stats.gpa'), { selector: 'a *' })).closest('a')!
    expect(within(gpa).getAllByText('—').length).toBeGreaterThan(0)
    const attendance = card(t('student:stats.attendance'))
    expect(within(attendance).getByText('—')).toBeInTheDocument()
  })

  it('shows the error state with a working retry', async () => {
    let calls = 0
    server.use(
      http.get('*/api/v1/student/summary', () => {
        calls++
        return calls === 1
          ? HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
          : HttpResponse.json(goldenStudentSummary)
      }),
    )
    await openDashboard()
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent(t('errors:loadFailed'))
    await userEvent.click(within(alert).getByRole('button', { name: t('common:retry') }))
    expect(await screen.findByText('2.68')).toBeInTheDocument()
  })
})

describe('header', () => {
  it('greets by first name and shows group and current semester', async () => {
    await openDashboard()
    expect(
      await screen.findByText(
        t('student:dashboard.caption', { group: 'IS-23-1', semester: '2026 Autumn' }),
      ),
    ).toBeInTheDocument()
  })
})

describe('cards', () => {
  it('the GPA trend has an accessible description with the values', async () => {
    await openDashboard()
    const chart = await screen.findByRole('img', {
      name: new RegExp(t('student:trend.chartLabel')),
    })
    expect(chart).toHaveAccessibleName(/2026 Spring 2\.68/)
  })

  it('the GPA trend shows an empty state before the first completed semester', async () => {
    server.use(http.get('*/api/v1/student/gpa-trend', () => HttpResponse.json({ items: [] })))
    await openDashboard()
    expect(await screen.findByText(t('student:trend.empty'))).toBeInTheDocument()
  })

  it('current grades list the subjects with a dash for missing values', async () => {
    await openDashboard()
    const card = (
      await screen.findByRole('heading', { name: t('student:currentGrades.title') })
    ).closest('[data-slot="card"]') as HTMLElement
    expect(await within(card).findByText('Operating Systems')).toBeInTheDocument()
    expect(
      within(card).getByRole('link', { name: t('student:currentGrades.all') }),
    ).toHaveAttribute('href', '/student/grades')
    const rows = within(card).getAllByRole('row').slice(1)
    expect(rows).toHaveLength(4)
    // RK1 only: RK2, exam, total and letter are dashes
    expect(within(rows[1]!).getAllByText('—')).toHaveLength(4)
  })

  it('the upcoming events card shows the three nearest events with a link to the catalog', async () => {
    await openDashboard()
    const card = (await screen.findByRole('heading', { name: t('student:events.title') })).closest(
      '[data-slot="card"]',
    ) as HTMLElement
    expect(await within(card).findByText('Careers in IT: Open Day')).toBeInTheDocument() // the nearest
    expect(within(card).getAllByRole('listitem')).toHaveLength(3)
    expect(within(card).getByRole('link', { name: t('student:events.all') })).toHaveAttribute(
      'href',
      '/student/events',
    )
  })

  it('the recent achievements card shows the last three with their status and an add button', async () => {
    await openDashboard()
    const card = (await screen.findByRole('heading', { name: t('student:recent.title') })).closest(
      '[data-slot="card"]',
    ) as HTMLElement
    expect(
      await within(card).findByText('Certificate: PostgreSQL Fundamentals'),
    ).toBeInTheDocument()
    expect(within(card).getByText(t('enums:achievementStatus.PENDING'))).toBeInTheDocument()
    expect(within(card).getByText(t('enums:achievementStatus.APPROVED'))).toBeInTheDocument()
    expect(within(card).getByRole('link', { name: t('student:recent.add') })).toHaveAttribute(
      'href',
      '/student/achievements/new',
    )
    expect(
      within(card).getByRole('link', { name: new RegExp('Silk Road Data Challenge') }),
    ).toHaveAttribute('href', '/student/achievements/ach-golden-hackathon')
  })

  it('both cards have empty states', async () => {
    server.use(
      http.get('*/api/v1/events', () => HttpResponse.json({ items: [], total: 0 })),
      http.get('*/api/v1/achievements', () => HttpResponse.json({ items: [], total: 0 })),
    )
    await openDashboard()
    expect(await screen.findByText(t('student:events.empty'))).toBeInTheDocument()
    expect(await screen.findByText(t('student:recent.empty'))).toBeInTheDocument()
  })

  it('current grades and the trend show an error state when their requests fail', async () => {
    const failure = () =>
      HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
    server.use(
      http.get('*/api/v1/student/grades', failure),
      http.get('*/api/v1/student/gpa-trend', failure),
    )
    await openDashboard()
    await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(2))
    for (const alert of screen.getAllByRole('alert')) {
      expect(within(alert).getByRole('button', { name: t('common:retry') })).toBeInTheDocument()
    }
  })

  it('current grades show their empty state', async () => {
    server.use(http.get('*/api/v1/student/grades', () => HttpResponse.json({ items: [] })))
    await openDashboard()
    expect(await screen.findByText(t('student:currentGrades.empty'))).toBeInTheDocument()
  })
})
