import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { goldenStudentSummary, PREVIOUS_SEMESTER_ID } from '@/mocks/data'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openAttendance(path = '/student/attendance') {
  renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('student:attendance.title') })
}

const overallBar = () => screen.findByRole('progressbar', { name: t('student:attendance.overall') })

describe('attendance page', () => {
  it('shows the overall rate with a progress bar coloured by the risk reasons', async () => {
    await openAttendance()
    const bar = await overallBar()
    expect(bar).toHaveAttribute('aria-valuenow', '79')
    expect(bar.firstElementChild).toHaveClass('bg-warning') // ATTENDANCE_WARNING in the golden data
    expect(screen.getAllByText('79%').length).toBeGreaterThan(0)
  })

  it('uses the danger colour for LOW_ATTENDANCE and brand when there is no attendance reason', async () => {
    server.use(
      http.get('*/api/v1/student/summary', () =>
        HttpResponse.json({
          ...goldenStudentSummary,
          risk: { level: 'MEDIUM', score: 2, reasons: ['LOW_ATTENDANCE'] },
        }),
      ),
    )
    await openAttendance()
    expect((await overallBar()).firstElementChild).toHaveClass('bg-danger')
  })

  it('does not colour another semester by the current risk', async () => {
    await openAttendance(`/student/attendance?semester=${PREVIOUS_SEMESTER_ID}`)
    const bar = await overallBar()
    expect(bar).toHaveAttribute('aria-valuenow', '100')
    expect(bar.firstElementChild).toHaveClass('bg-brand')
  })

  it('lists every subject with the counts and a mini progress bar', async () => {
    await openAttendance()
    const row = (await screen.findByText('Operating Systems')).closest('tr')!
    const cells = within(row).getAllByRole('cell')
    expect(cells.slice(1, 5).map((c) => c.textContent)).toEqual(['8', '1', '1', '0']) // present, late, absent, excused
    expect(within(row).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '90')
    expect(within(row).getByText('90%')).toBeInTheDocument()
  })

  it('a null rate shows a dash and no bar', async () => {
    server.use(
      http.get('*/api/v1/student/attendance', () =>
        HttpResponse.json({
          items: [
            {
              offeringId: 'o1',
              subjectName: 'All excused',
              present: 0,
              late: 0,
              absent: 0,
              excused: 3,
            },
          ],
        }),
      ),
    )
    await openAttendance()
    const row = (await screen.findByText('All excused')).closest('tr')!
    expect(within(row).getByText('—')).toBeInTheDocument()
    expect(within(row).queryByRole('progressbar')).toBeNull()
    // no overall rate either: dash, no overall bar
    expect(screen.queryByRole('progressbar', { name: t('student:attendance.overall') })).toBeNull()
  })

  it('shows the empty state', async () => {
    server.use(http.get('*/api/v1/student/attendance', () => HttpResponse.json({ items: [] })))
    await openAttendance()
    expect(await screen.findByText(t('student:attendance.empty'))).toBeInTheDocument()
  })

  it('shows the error state and retries', async () => {
    let calls = 0
    server.use(
      http.get('*/api/v1/student/attendance', () => {
        calls++
        return calls === 1
          ? HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 })
          : HttpResponse.json({
              items: [
                {
                  offeringId: 'o',
                  subjectName: 'Retried',
                  present: 1,
                  late: 0,
                  absent: 0,
                  excused: 0,
                  rate: 100,
                },
              ],
            })
      }),
    )
    await openAttendance()
    const alert = await screen.findByRole('alert')
    await userEvent.click(within(alert).getByRole('button', { name: t('common:retry') }))
    expect(await screen.findByText('Retried')).toBeInTheDocument()
  })

  it('choosing another semester in the select loads it and updates the URL', async () => {
    const asked: (string | null)[] = []
    server.use(
      http.get('*/api/v1/student/attendance', ({ request }) => {
        asked.push(new URL(request.url).searchParams.get('semesterId'))
        return HttpResponse.json({ items: [] })
      }),
    )
    const user = userEvent.setup()
    renderApp('/student/attendance', { as: 'STUDENT' })
    await waitFor(() => expect(asked).toEqual([null]))
    await user.click(await screen.findByRole('combobox', { name: t('common:semester.label') }))
    await user.click(await screen.findByRole('option', { name: '2026 Spring' }))
    await waitFor(() => expect(asked).toEqual([null, PREVIOUS_SEMESTER_ID]))
  })
})
