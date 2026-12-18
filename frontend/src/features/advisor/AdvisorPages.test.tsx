import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

describe('advisor dashboard', () => {
  it('shows the group numbers, the risk split, who needs attention and what waits for review', async () => {
    renderApp('/advisor', { as: 'ADVISOR' })
    expect(
      await screen.findByRole('heading', {
        name: t('advisor:dashboard.title', { group: 'IS-23-1' }),
      }),
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('main')).getByText(t('advisor:stats.students')).nextSibling,
    ).toHaveTextContent('20')
    const bar = screen.getByRole('img', {
      name: /Низкий риск: \d+, Средний риск: \d+, Высокий риск: \d+/,
    })
    expect(bar).toBeInTheDocument()
    // the golden student needs attention: medium risk with the reasons in plain words
    expect((await screen.findAllByText('Айгерим Талгатовна Касымова')).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/Discrete Mathematics/).length).toBeGreaterThan(0)
    // the oldest pending achievements and the link to all of them
    expect(await screen.findByRole('link', { name: t('advisor:waiting.all') })).toHaveAttribute(
      'href',
      '/advisor/reviews',
    )
  })

  it('the pending card of the stat grid leads to the reviews', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor', { as: 'ADVISOR' })
    await user.click(
      await screen.findByRole('link', { name: new RegExp(t('advisor:stats.pending')) }),
    )
    expect(router.state.location.pathname).toBe('/advisor/reviews')
  })

  it('a row of the attention table opens the student', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor', { as: 'ADVISOR' })
    await user.click(await screen.findByText('Азамат Козлов'))
    expect(router.state.location.pathname).toBe('/advisor/students/p1-19')
  })
})

describe('advisor students', () => {
  const rows = () => screen.getAllByRole('row').slice(1)

  it('lists the group with the number under the name', async () => {
    renderApp('/advisor/students', { as: 'ADVISOR' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    expect(rows()).toHaveLength(20)
    expect(screen.getByText('2023-116')).toBeInTheDocument()
  })

  it('the risk filter narrows the table and lives in the URL', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor/students', { as: 'ADVISOR' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    await user.click(screen.getByRole('combobox', { name: t('advisor:students.riskLabel') }))
    await user.click(await screen.findByRole('option', { name: t('enums:risk.HIGH') }))
    await waitFor(() => expect(rows().length).toBeLessThan(20))
    expect(router.state.location.search).toBe('?risk=HIGH')
    for (const r of rows()) expect(within(r).getByText(t('enums:risk.HIGH'))).toBeInTheDocument()
  })

  it('searches by name after the typing pauses and puts it in the URL', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor/students', { as: 'ADVISOR' })
    await screen.findByText('Айгерим Талгатовна Касымова')
    await user.type(
      screen.getByRole('textbox', { name: t('advisor:students.searchLabel') }),
      'айгерим',
    )
    await waitFor(() => expect(rows()).toHaveLength(1), { timeout: 3000 })
    expect(router.state.location.search).toBe('?q=%D0%B0%D0%B9%D0%B3%D0%B5%D1%80%D0%B8%D0%BC')
  })

  it('shows an empty state when nobody matches', async () => {
    const user = userEvent.setup()
    renderApp('/advisor/students?q=zzzz', { as: 'ADVISOR' })
    expect(await screen.findByText(t('advisor:students.empty'))).toBeInTheDocument()
    await user.clear(screen.getByRole('textbox', { name: t('advisor:students.searchLabel') }))
    await screen.findByText('Айгерим Талгатовна Касымова', {}, { timeout: 3000 })
  })

  it('a row opens the student page', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor/students', { as: 'ADVISOR' })
    await user.click(await screen.findByText('Айгерим Талгатовна Касымова'))
    expect(router.state.location.pathname).toBe('/advisor/students/u-student')
  })
})

describe('advisor rating', () => {
  it('ranks the group without a "You" row, switches the mode and opens the student', async () => {
    const user = userEvent.setup()
    const { router } = renderApp('/advisor/rating', { as: 'ADVISOR' })
    expect(
      await screen.findByRole('heading', { name: t('advisor:rating.title', { group: 'IS-23-1' }) }),
    ).toBeInTheDocument()
    await screen.findByText('Айгерим Талгатовна Касымова')
    expect(screen.queryByText(t('student:rating.you'))).toBeNull()
    await user.click(screen.getByRole('button', { name: t('student:rating.modes.gpa_plus') }))
    await waitFor(() => expect(router.state.location.search).toBe('?mode=gpa_plus'))
    await user.click(await screen.findByText('Айгерим Талгатовна Касымова'))
    expect(router.state.location.pathname).toBe('/advisor/students/u-student')
  })
})
