import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { todayISO } from '@/lib/format'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

async function openAttendance() {
  const user = userEvent.setup()
  renderApp('/teacher/offerings/off-os?tab=attendance', { as: 'TEACHER' })
  await screen.findByRole('heading', { name: 'Operating Systems' })
  await screen.findByRole('group', {
    name: t('teacher:attendance.statusLabel', { name: 'Алия Нурпеисова' }),
  })
  return user
}

const statusGroup = (name: string) =>
  screen.getByRole('group', { name: t('teacher:attendance.statusLabel', { name }) })
const press = (name: string, status: string) =>
  within(statusGroup(name)).getByRole('button', {
    name: t(`teacher:attendance.statuses.${status}`),
  })
const saveButton = () => screen.getByRole('button', { name: t('teacher:attendance.save') })

describe('attendance tab', () => {
  it('"Mark all present" fills every row', async () => {
    const user = await openAttendance()
    await user.click(screen.getByRole('button', { name: t('teacher:attendance.markAll') }))
    for (const name of ['Айгерим Талгатовна Касымова', 'Алия Нурпеисова', 'Сабина Омарова'])
      expect(press(name, 'PRESENT')).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByText(/Присутствовали: 8 /)).toBeInTheDocument()
  })

  it('counts the statuses and saves only the changed rows', async () => {
    let body: { date: string; items: { studentId: string; status: string }[] } | undefined
    server.use(
      http.put('*/api/v1/teacher/offerings/:id/attendance', async ({ request }) => {
        body = (await request.json()) as typeof body
        return HttpResponse.json({
          date: body!.date,
          startDate: '2026-09-07',
          endDate: '2026-12-25',
          items: [],
        })
      }),
    )
    const user = await openAttendance()
    expect(saveButton()).toBeDisabled()
    await user.click(press('Алия Нурпеисова', 'LATE'))
    await user.click(press('Сабина Омарова', 'ABSENT'))
    expect(screen.getByText(/Опоздали: 1 · Отсутствовали: 1/)).toBeInTheDocument()
    await user.click(saveButton())
    expect(await screen.findByText(t('teacher:attendance.saved'))).toBeInTheDocument()
    expect(body?.items).toEqual([
      { studentId: 'os-s2', status: 'LATE' },
      { studentId: 'os-s8', status: 'ABSENT' },
    ])
  })

  it('shows the marks that are already saved for the day', async () => {
    const user = await openAttendance()
    await user.click(press('Алия Нурпеисова', 'EXCUSED'))
    await user.click(saveButton())
    await screen.findByText(t('teacher:attendance.saved'))
    await waitFor(() =>
      expect(press('Алия Нурпеисова', 'EXCUSED')).toHaveAttribute('aria-pressed', 'true'),
    )
    expect(saveButton()).toBeDisabled()
  })

  it('does not offer days that have not come yet', async () => {
    await openAttendance()
    const input = screen.getByLabelText(t('teacher:attendance.date'))
    // the later of "today" and the end of the semester can never be picked: the smaller of the two is the limit
    expect((input as HTMLInputElement).max).toBe([todayISO(), '2026-12-25'].sort()[0])
    expect((input as HTMLInputElement).min).toBe('2026-09-07')
  })

  it('shows the date error of the server', async () => {
    server.use(
      http.put('*/api/v1/teacher/offerings/:id/attendance', () =>
        HttpResponse.json(
          { error: { code: 'validation', message: 'x', fields: { date: 'out_of_range' } } },
          { status: 422 },
        ),
      ),
    )
    const user = await openAttendance()
    await user.click(press('Алия Нурпеисова', 'LATE'))
    await user.click(saveButton())
    expect(await screen.findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })
})

describe('students tab', () => {
  it('lists the students read-only with attendance, total and risk', async () => {
    renderApp('/teacher/offerings/off-os?tab=students', { as: 'TEACHER' })
    await screen.findByRole('heading', { name: 'Operating Systems' })
    const rows = await screen.findAllByRole('row')
    expect(rows.length).toBeGreaterThan(8)
    expect(
      within(screen.getAllByRole('tabpanel', { hidden: false })[0]!).queryAllByRole('textbox'),
    ).toHaveLength(0)
    expect(screen.getByText(t('enums:risk.HIGH'))).toBeInTheDocument()
  })
})

describe('leaving the offering page', () => {
  it('asks before leaving with unsaved attendance marks', async () => {
    const user = await openAttendance()
    await user.click(press('Алия Нурпеисова', 'LATE'))
    await user.click(screen.getByRole('link', { name: new RegExp(t('teacher:offering.back')) }))
    expect(await screen.findByRole('alertdialog')).toBeInTheDocument()
  })
})
