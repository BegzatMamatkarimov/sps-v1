import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { GradeChange } from '@/api/teacher.types'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { teacherDb } from '@/mocks/teacher'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

/** The first student of Operating Systems: 78 / 82 / 90, no unsaved changes. */
async function open(path = '/teacher/offerings/off-os') {
  const view = renderApp(path, { as: 'TEACHER' })
  await screen.findByRole('heading', { name: 'Operating Systems' })
  await screen.findByRole('table')
  return view
}

const cell = (name: string, kind: 'rk1' | 'rk2' | 'exam') =>
  screen.getByRole('textbox', {
    name: t('teacher:gradebook.cellLabel', { kind: t(`teacher:columns.${kind}`), name }),
  })
const AIGERIM = 'Айгерим Талгатовна Касымова'
const bar = () => screen.queryByRole('region', { name: /несохранённ/ })

describe('gradebook', () => {
  it('shows the stored scores, totals and letters', async () => {
    await open()
    expect(cell(AIGERIM, 'rk1')).toHaveValue('78')
    const row = screen.getByRole('row', { name: new RegExp(AIGERIM) })
    expect(within(row).getByText('B')).toBeInTheDocument() // 23.4 + 24.6 + 36 = 84
  })

  it('marks a changed cell dirty, counts the changes and brings the bar up', async () => {
    const user = userEvent.setup()
    await open()
    expect(bar()).toBeNull()
    await user.clear(cell(AIGERIM, 'rk1'))
    await user.type(cell(AIGERIM, 'rk1'), '85')
    await user.clear(cell('Алия Нурпеисова', 'exam'))
    await user.type(cell('Алия Нурпеисова', 'exam'), '99')
    expect(
      await screen.findByText(t('teacher:gradebook.unsaved', { count: 2 })),
    ).toBeInTheDocument()
    expect(cell(AIGERIM, 'rk1')).toHaveAttribute('data-dirty')
    // typing the stored value back is not a change
    await user.clear(cell(AIGERIM, 'rk1'))
    await user.type(cell(AIGERIM, 'rk1'), '78')
    expect(screen.getByText(t('teacher:gradebook.unsaved', { count: 1 }))).toBeInTheDocument()
  })

  it('blocks saving while a value is not an integer from 0 to 100', async () => {
    const user = userEvent.setup()
    await open()
    await user.clear(cell(AIGERIM, 'rk2'))
    await user.type(cell(AIGERIM, 'rk2'), '101')
    expect(cell(AIGERIM, 'rk2')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('button', { name: t('teacher:gradebook.save') })).toBeDisabled()
    await user.clear(cell(AIGERIM, 'rk2'))
    await user.type(cell(AIGERIM, 'rk2'), '7.5')
    expect(cell(AIGERIM, 'rk2')).toHaveAttribute('aria-invalid', 'true')
    await user.clear(cell(AIGERIM, 'rk2'))
    await user.type(cell(AIGERIM, 'rk2'), '88')
    expect(cell(AIGERIM, 'rk2')).not.toHaveAttribute('aria-invalid')
    expect(screen.getByRole('button', { name: t('teacher:gradebook.save') })).toBeEnabled()
  })

  it('sends only the changed cells and replaces the totals with the server answer', async () => {
    let sent: GradeChange[] = []
    server.use(
      http.put('*/api/v1/teacher/offerings/:id/grades', async ({ params, request }) => {
        sent = ((await request.json()) as { items: GradeChange[] }).items
        const res = teacherDb.saveGrades(String(params.id), sent)
        return HttpResponse.json(res.detail)
      }),
    )
    const user = userEvent.setup()
    await open()
    await user.clear(cell(AIGERIM, 'exam'))
    await user.type(cell(AIGERIM, 'exam'), '100')
    await user.clear(cell('Данияр Сейткалиев', 'rk1')) // empty deletes the grade
    // the changed row keeps its stored total (dimmed) until the server has computed the new one
    const row = screen.getByRole('row', { name: new RegExp(AIGERIM) })
    expect(within(row).getByText('B').className).toContain('text-muted-foreground')
    await user.click(screen.getByRole('button', { name: t('teacher:gradebook.save') }))
    expect(await screen.findByText(t('teacher:gradebook.saved'))).toBeInTheDocument()
    expect(sent).toEqual([
      { studentId: 'os-s1', kind: 'EXAM', score: 100 },
      { studentId: 'os-s3', kind: 'RK1', score: null },
    ])
    await waitFor(() => expect(bar()).toBeNull())
    expect(cell(AIGERIM, 'exam')).toHaveValue('100')
    expect(
      within(screen.getByRole('row', { name: new RegExp(AIGERIM) })).getByText('B+'),
    ).toBeInTheDocument() // 23.4 + 24.6 + 40 = 88
  })

  it('discards the changes', async () => {
    const user = userEvent.setup()
    await open()
    await user.clear(cell(AIGERIM, 'rk1'))
    await user.type(cell(AIGERIM, 'rk1'), '10')
    await user.click(screen.getByRole('button', { name: t('teacher:gradebook.discard') }))
    expect(cell(AIGERIM, 'rk1')).toHaveValue('78')
    expect(bar()).toBeNull()
  })

  it('marks the cell the server refused', async () => {
    server.use(
      http.put('*/api/v1/teacher/offerings/:id/grades', () =>
        HttpResponse.json(
          {
            error: {
              code: 'validation',
              message: 'x',
              fields: { 'items[0].score': 'out_of_range' },
            },
          },
          { status: 422 },
        ),
      ),
    )
    const user = userEvent.setup()
    await open()
    await user.clear(cell(AIGERIM, 'rk1'))
    await user.type(cell(AIGERIM, 'rk1'), '90')
    await user.click(screen.getByRole('button', { name: t('teacher:gradebook.save') }))
    await waitFor(() => expect(cell(AIGERIM, 'rk1')).toHaveAttribute('aria-invalid', 'true'))
    expect(bar()).not.toBeNull() // nothing was lost
  })

  it('moves between cells with the arrow keys and Enter', async () => {
    const user = userEvent.setup()
    await open()
    await user.click(cell(AIGERIM, 'rk1'))
    await user.keyboard('{ArrowDown}')
    expect(cell('Алия Нурпеисова', 'rk1')).toHaveFocus()
    await user.keyboard('{ArrowRight}') // the caret is selected as a whole: it moves on
    expect(cell('Алия Нурпеисова', 'rk2')).toHaveFocus()
    await user.keyboard('{Enter}')
    expect(cell('Данияр Сейткалиев', 'rk2')).toHaveFocus()
    await user.keyboard('{ArrowUp}{ArrowUp}')
    expect(cell(AIGERIM, 'rk2')).toHaveFocus()
  })

  it('asks before leaving with unsaved changes', async () => {
    const user = userEvent.setup()
    const { router } = await open()
    await user.clear(cell(AIGERIM, 'rk1'))
    await user.type(cell(AIGERIM, 'rk1'), '12')
    await user.click(screen.getByRole('link', { name: new RegExp(t('teacher:offering.back')) }))
    const dialog = await screen.findByRole('alertdialog')
    expect(within(dialog).getByText(t('teacher:gradebook.leaveTitle'))).toBeInTheDocument()
    await user.click(within(dialog).getByRole('button', { name: t('common:cancel') }))
    expect(router.state.location.pathname).toBe('/teacher/offerings/off-os')
    await user.click(screen.getByRole('link', { name: new RegExp(t('teacher:offering.back')) }))
    await user.click(
      await within(await screen.findByRole('alertdialog')).findByRole('button', {
        name: t('teacher:gradebook.leaveGo'),
      }),
    )
    await waitFor(() => expect(router.state.location.pathname).toBe('/teacher'))
  })

  it('leaves freely without changes', async () => {
    const user = userEvent.setup()
    const { router } = await open()
    await user.click(screen.getByRole('link', { name: new RegExp(t('teacher:offering.back')) }))
    await waitFor(() => expect(router.state.location.pathname).toBe('/teacher'))
  })

  it('says so when the offering does not exist', async () => {
    renderApp('/teacher/offerings/nope', { as: 'TEACHER' })
    expect(await screen.findByText(t('teacher:offering.notFound'))).toBeInTheDocument()
  })
})
