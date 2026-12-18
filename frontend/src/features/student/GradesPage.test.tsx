import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { goldenStudentSummary, PREVIOUS_SEMESTER_ID } from '@/mocks/data'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openGrades(path = '/student/grades') {
  const view = renderApp(path, { as: 'STUDENT' })
  await screen.findByRole('heading', { name: t('student:grades.title') })
  return view
}

const rowOf = async (subject: string) => (await screen.findByText(subject)).closest('tr')!

describe('grades page', () => {
  it('shows the current semester by default: only RK1, everything else is a dash', async () => {
    await openGrades()
    const row = await rowOf('Operating Systems')
    expect(within(row).getByText('78')).toBeInTheDocument() // RK1
    // RK2, exam, total, letter and points are dashes
    expect(within(row).getAllByText('—')).toHaveLength(5)
  })

  it('shows semester GPA and credits for a completed semester, with totals and letters', async () => {
    await openGrades(`/student/grades?semester=${PREVIOUS_SEMESTER_ID}`)
    const alg = await rowOf('Algorithms and Data Structures')
    expect(within(alg).getAllByText('85')).toHaveLength(2) // RK2 and the total
    expect(within(alg).getByText('B+')).toBeInTheDocument()
    expect(within(alg).getByText('3.33')).toBeInTheDocument()
    // the stat cards come before the table, whose header repeats "Credits"
    const stat = (label: string) => within(screen.getAllByText(label)[0]!.parentElement!)
    expect(stat(t('student:grades.semesterGpa')).getByText('2.68')).toBeInTheDocument()
    expect(stat(t('student:grades.credits')).getByText('15')).toBeInTheDocument() // 5 + 3 + 3 + 4
  })

  it('a total below 50 gets the danger style, other totals do not', async () => {
    await openGrades(`/student/grades?semester=${PREVIOUS_SEMESTER_ID}`)
    // the debts come from the risk reasons of the API, not from a number in the browser
    const failing = within(await rowOf('Discrete Mathematics')).getByText('48')
    await waitFor(() => expect(failing).toHaveClass('text-danger'))
    const passing = within(await rowOf('Databases')).getByText('68')
    expect(passing).not.toHaveClass('text-danger')
  })

  it('sorts the subjects by name and shows the code under the name', async () => {
    await openGrades(`/student/grades?semester=${PREVIOUS_SEMESTER_ID}`)
    await screen.findByText('Databases')
    const names = screen
      .getAllByRole('row')
      .slice(1)
      .map((r) => within(r).getAllByRole('cell')[0]!.textContent)
    expect(names).toEqual([
      'Algorithms and Data StructuresALG',
      'DatabasesDB',
      'Discrete MathematicsDM',
      'Web DevelopmentWEB',
    ])
  })

  it('changing the semester updates the URL and refetches', async () => {
    const requested: (string | null)[] = []
    server.use(
      http.get('*/api/v1/student/grades', ({ request }) => {
        requested.push(new URL(request.url).searchParams.get('semesterId'))
        return HttpResponse.json({ items: [] })
      }),
    )
    const user = userEvent.setup()
    const { router } = await openGrades()
    await waitFor(() => expect(requested).toEqual([null])) // the current semester: no parameter
    await user.click(screen.getByRole('combobox', { name: t('common:semester.label') }))
    await user.click(await screen.findByRole('option', { name: '2026 Spring' }))
    await waitFor(() => expect(requested).toEqual([null, PREVIOUS_SEMESTER_ID]))
    expect(router.state.location.search).toBe(`?semester=${PREVIOUS_SEMESTER_ID}`)
    // choosing the current semester again drops the parameter
    await user.click(screen.getByRole('combobox', { name: t('common:semester.label') }))
    await user.click(await screen.findByRole('option', { name: /2026 Autumn/ }))
    await waitFor(() => expect(router.state.location.search).toBe(''))
  })

  it('the danger style follows the risk reasons: no debt, no red', async () => {
    server.use(
      http.get('*/api/v1/student/summary', () =>
        HttpResponse.json({
          ...goldenStudentSummary,
          risk: { level: 'LOW', score: 0, reasons: [] },
        }),
      ),
    )
    await openGrades(`/student/grades?semester=${PREVIOUS_SEMESTER_ID}`)
    expect(within(await rowOf('Discrete Mathematics')).getByText('48')).not.toHaveClass(
      'text-danger',
    )
  })

  it('shows the empty state when the semester has no subjects', async () => {
    server.use(http.get('*/api/v1/student/grades', () => HttpResponse.json({ items: [] })))
    await openGrades()
    expect(await screen.findByText(t('student:grades.empty'))).toBeInTheDocument()
  })

  it('shows an error state with retry', async () => {
    server.use(
      http.get('*/api/v1/student/grades', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    await openGrades()
    expect(await screen.findByRole('alert')).toHaveTextContent(t('errors:loadFailed'))
  })

  it('an unknown semester in the URL shows the error state, not a crash', async () => {
    await openGrades('/student/grades?semester=nope')
    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })
})
