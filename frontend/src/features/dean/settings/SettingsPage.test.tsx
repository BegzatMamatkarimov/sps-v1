import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

afterEach(() => server.events.removeAllListeners())

const t = (key: string, options: Record<string, string | number> = {}) => i18n.t(key, options)

async function openPage(tab = '') {
  const view = renderApp(`/dean/settings${tab}`, { as: 'DEAN' })
  await screen.findByRole('heading', { name: t('dean:settings.title') })
  return view
}

function capture<T extends Record<string, unknown>>(method: 'put', url: string) {
  const sent: T[] = []
  server.use(
    http[method](url, async ({ request }) => {
      const body = (await request.json()) as T
      sent.push(body)
      return HttpResponse.json(body)
    }),
  )
  return sent
}

describe('settings: weights', () => {
  it('shows the stored weights and their sum', async () => {
    await openPage()
    expect(await screen.findByLabelText(t('dean:settings.fields.score_weights.rk1'))).toHaveValue(
      '0.3',
    )
    expect(screen.getByLabelText(t('dean:settings.fields.score_weights.exam'))).toHaveValue('0.4')
    expect(screen.getByRole('status')).toHaveTextContent(t('dean:settings.weightsSum', { sum: 1 }))
  })

  it('blocks Save while the weights do not sum to 1, and sends the numbers when they do', async () => {
    const user = userEvent.setup()
    const sent = capture<{ value: Record<string, number> }>(
      'put',
      '*/api/v1/dean/settings/score_weights',
    )
    await openPage()
    const exam = await screen.findByLabelText(t('dean:settings.fields.score_weights.exam'))
    await user.clear(exam)
    await user.type(exam, '0,5')
    expect(screen.getByRole('status')).toHaveTextContent(t('dean:settings.weightsSumBad'))
    const save = screen.getByRole('button', { name: t('dean:settings.save') })
    expect(save).toBeDisabled()

    const rk1 = screen.getByLabelText(t('dean:settings.fields.score_weights.rk1'))
    await user.clear(rk1)
    await user.type(rk1, '0.2')
    expect(save).toBeEnabled()
    await user.click(save)
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({ value: { rk1: 0.2, rk2: 0.3, exam: 0.5 } })
    expect(await screen.findByText(t('dean:settings.saved'))).toBeInTheDocument()
  })
})

describe('settings: risk', () => {
  it('shows the error the server puts on a field', async () => {
    const user = userEvent.setup()
    await openPage('?tab=risk')
    const field = await screen.findByLabelText(t('dean:settings.fields.risk.debt_below'))
    await user.clear(field)
    await user.type(field, '150')
    await user.click(screen.getByRole('button', { name: t('dean:settings.save') }))
    expect(await screen.findByText(t('errors:fields.out_of_range'))).toBeInTheDocument()
  })

  it('a value that is not a number is refused before sending', async () => {
    const user = userEvent.setup()
    const sent = capture<Record<string, unknown>>('put', '*/api/v1/dean/settings/risk')
    await openPage('?tab=risk')
    const field = await screen.findByLabelText(t('dean:settings.fields.risk.gpa_low'))
    await user.clear(field)
    await user.type(field, 'abc')
    await user.click(screen.getByRole('button', { name: t('dean:settings.save') }))
    expect(await screen.findByText(t('errors:fields.invalid'))).toBeInTheDocument()
    expect(sent).toHaveLength(0)
  })
})

describe('settings: grade scale', () => {
  const rowInput = (n: number, column: string) =>
    screen.getByLabelText(
      `${t('dean:settings.scale.row', { n })}: ${t(`dean:settings.scale.columns.${column}`)}`,
    )

  it('shows the scale; a gap disables Save and names the first uncovered score', async () => {
    const user = userEvent.setup()
    await openPage('?tab=scale')
    expect(await screen.findByDisplayValue('FX')).toBeInTheDocument()
    const save = screen.getByRole('button', { name: t('dean:settings.save') })
    expect(save).toBeEnabled()

    await user.clear(rowInput(1, 'max')) // F: 0..24 → 0..20, so 21 is uncovered
    await user.type(rowInput(1, 'max'), '20')
    expect(screen.getByRole('alert')).toHaveTextContent(
      t('dean:settings.scale.problems.gap', { from: 21 }),
    )
    expect(save).toBeDisabled()

    await user.clear(rowInput(1, 'max'))
    await user.type(rowInput(1, 'max'), '24')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(save).toBeEnabled()
  })

  it('removing a range leaves a gap; adding rows works; a valid scale is sent sorted', async () => {
    const user = userEvent.setup()
    const sent = capture<{ items: { min: number }[] }>('put', '*/api/v1/dean/grade-scale')
    await openPage('?tab=scale')
    await screen.findByDisplayValue('FX')
    await user.click(
      screen.getByRole('button', { name: t('dean:settings.scale.remove', { n: 2 }) }),
    )
    expect(screen.getByRole('alert')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: t('dean:settings.scale.add') }))
    expect(
      screen.getAllByRole('group', {
        name: new RegExp('^' + t('dean:settings.scale.row', { n: '' }).trim()),
      }),
    ).toHaveLength(12) // 11 + the new one
    await user.click(
      screen.getByRole('button', { name: t('dean:settings.scale.remove', { n: 12 }) }),
    )
    // the lowest range now covers 0..49
    await user.clear(rowInput(1, 'max'))
    await user.type(rowInput(1, 'max'), '49')
    await user.click(screen.getByRole('button', { name: t('dean:settings.save') }))
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]!.items.map((r) => r.min)).toEqual([0, 50, 55, 60, 65, 70, 75, 80, 85, 90, 95])
  })
})

describe('settings: points', () => {
  it('shows every type and level and sends all 20 cells', async () => {
    const user = userEvent.setup()
    const sent = capture<{ items: { type: string; level: string; points: number }[] }>(
      'put',
      '*/api/v1/dean/achievement-points',
    )
    await openPage('?tab=points')
    const cell = await screen.findByLabelText(
      t('dean:settings.points.cell', { type: 'Хакатон', level: 'Победитель' }),
    )
    expect(cell).toHaveValue('30')
    await user.clear(cell)
    await user.type(cell, '40')
    await user.click(screen.getByRole('button', { name: t('dean:settings.save') }))
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]!.items).toHaveLength(20)
    expect(sent[0]!.items.find((c) => c.type === 'HACKATHON' && c.level === 'WINNER')?.points).toBe(
      40,
    )
  })

  it('an empty cell disables Save', async () => {
    const user = userEvent.setup()
    await openPage('?tab=points')
    const cell = await screen.findByLabelText(
      t('dean:settings.points.cell', { type: 'Спорт', level: 'Участник' }),
    )
    await user.clear(cell)
    expect(screen.getByRole('button', { name: t('dean:settings.save') })).toBeDisabled()
    expect(within(document.body).getAllByRole('textbox')).toHaveLength(20)
  })
})

describe('settings: risk method and assistant', () => {
  it('saves the chosen risk method as a plain string', async () => {
    const user = userEvent.setup()
    const sent = capture<{ value: string }>('put', '*/api/v1/dean/settings/risk_method')
    await openPage('?tab=risk')
    const select = await screen.findByRole('combobox', {
      name: t('dean:settings.riskMethod.label'),
    })
    expect(select).toHaveTextContent(t('common:riskMethod.RULES'))
    const apply = screen.getByRole('button', { name: t('dean:settings.riskMethod.apply') })
    expect(apply).toBeDisabled() // nothing changed yet
    await user.click(select)
    await user.click(await screen.findByRole('option', { name: t('common:riskMethod.ML') }))
    await user.click(apply)
    await waitFor(() => expect(sent).toHaveLength(1))
    expect(sent[0]).toEqual({ value: 'ML' })
  })

  it('shows the provider status: configured, rate limited, not configured', async () => {
    await openPage('?tab=assistant')
    expect(await screen.findByText('groq')).toBeInTheDocument()
    expect(screen.getByText(t('dean:settings.assistant.error.rate_limited'))).toBeInTheDocument()
    expect(screen.getByText(t('dean:settings.assistant.state.notConfigured'))).toBeInTheDocument()
  })

  it('shows an error with retry when the status cannot be loaded', async () => {
    server.use(
      http.get('*/api/v1/dean/ai/status', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    await openPage('?tab=assistant')
    expect(await screen.findByRole('button', { name: t('common:retry') })).toBeInTheDocument()
  })
})
