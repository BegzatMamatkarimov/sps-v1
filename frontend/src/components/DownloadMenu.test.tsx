import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { renderApp } from '@/test/renderApp'

const t = (key: string) => i18n.t(key)

/** Opens the "Download" (or the given) menu and returns its links as `label -> href`. */
async function openMenu(name: string = t('reports:download')) {
  const user = userEvent.setup()
  await user.click(await screen.findByRole('button', { name }))
  const menu = await screen.findByRole('menu')
  return Object.fromEntries(
    within(menu)
      .getAllByRole('menuitem')
      .map((i) => [i.textContent, i.getAttribute('href')]),
  )
}

describe('download menus by role and screen', () => {
  it('a student downloads their own transcript on the grades page (no studentId)', async () => {
    renderApp('/student/grades', { as: 'STUDENT' })
    expect(await openMenu()).toEqual({
      [t('reports:transcriptPdf')]: '/api/v1/reports/transcript?format=pdf',
      [t('reports:transcriptXlsx')]: '/api/v1/reports/transcript?format=xlsx',
    })
  })

  it('a student downloads the portfolio on the achievements page', async () => {
    renderApp('/student/achievements', { as: 'STUDENT' })
    expect(await openMenu()).toEqual({
      [t('reports:portfolioPdf')]: '/api/v1/reports/portfolio?format=pdf',
    })
  })

  it.each([
    ['ADVISOR', '/advisor/students/u-student'],
    ['DEAN', '/dean/students/u-student'],
  ] as const)('the %s gets the transcript and the portfolio of the student', async (role, path) => {
    renderApp(path, { as: role })
    const links = await openMenu()
    expect(Object.keys(links)).toEqual([
      t('reports:transcriptPdf'),
      t('reports:transcriptXlsx'),
      t('reports:portfolioPdf'),
    ])
    expect(links[t('reports:portfolioPdf')]).toBe(
      '/api/v1/reports/portfolio?format=pdf&studentId=u-student',
    )
  })

  it('the advisor downloads the report of their group from the dashboard', async () => {
    renderApp('/advisor', { as: 'ADVISOR' })
    const links = await openMenu(t('reports:groupMenu'))
    expect(Object.keys(links)).toEqual([t('reports:groupPdf'), t('reports:groupXlsx')])
    expect(links[t('reports:groupXlsx')]).toMatch(/^\/api\/v1\/reports\/group\/[^/]+\?format=xlsx$/)
  })

  it('the dean has a named report menu on every group row, and using it does not open the row', async () => {
    renderApp('/dean', { as: 'DEAN' })
    const user = userEvent.setup()
    const buttons = await screen.findAllByRole('button', {
      name: new RegExp(`^${i18n.t('reports:groupMenuFor', { name: '' }).trim()}`),
    })
    expect(buttons.length).toBeGreaterThanOrEqual(2)
    expect(new Set(buttons.map((b) => b.getAttribute('aria-label'))).size).toBe(buttons.length)
    await user.click(buttons[0]!)
    expect(await screen.findByRole('menu')).toBeInTheDocument()
    // the row would have opened the students list: the analytics page is still shown
    expect(
      screen.getByRole('heading', { name: t('dean:analytics.title'), hidden: true }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('heading', { name: t('dean:students.title'), hidden: true }),
    ).toBeNull()
  })

  it('a teacher has no downloads on their pages', async () => {
    renderApp('/teacher', { as: 'TEACHER' })
    await screen.findByRole('heading', { level: 1 })
    expect(screen.queryByRole('button', { name: t('reports:download') })).toBeNull()
  })
})
