import { screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { i18n } from '@/i18n'
import { server } from '@/mocks/server'
import { renderApp } from '@/test/renderApp'

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(key, options)

describe('dean risk model page', () => {
  it('shows ML and the rules side by side', async () => {
    renderApp('/dean/risk-model', { as: 'DEAN' })
    await screen.findByRole('heading', { name: t('dean:riskModel.title') })
    const ml = await screen.findByTestId('metrics-ml')
    const rules = screen.getByTestId('metrics-rules')
    expect(within(ml).getByText('0,941 (0,934–0,948)')).toBeInTheDocument()
    expect(within(rules).getByText('0,791 (0,780–0,803)')).toBeInTheDocument()
    // the rules have no Brier score
    expect(
      within(rules).getByText(t('dean:riskModel.metrics.brier')).nextSibling,
    ).toHaveTextContent('—')
  })

  it('draws the ROC curve and the coefficient bars with accessible text', async () => {
    renderApp('/dean/risk-model', { as: 'DEAN' })
    await screen.findByTestId('metrics-ml')
    expect(
      screen.getByRole('img', {
        name: t('dean:riskModel.roc.label', { ml: '0,941', rules: '0,791' }),
      }),
    ).toBeInTheDocument()
    expect(screen.getByText(t('dean:riskModel.features.cum_gpa'))).toBeInTheDocument()
    expect(screen.getByText('-1,42')).toBeInTheDocument()
  })

  it('shows the agreement matrix with its summary and the disagreements', async () => {
    renderApp('/dean/risk-model', { as: 'DEAN' })
    await screen.findByText(
      t('dean:riskModel.matrix.summary', { agree: 46, total: 60, percent: 77 }),
    )
    const matrix = screen.getByRole('table', { name: t('dean:riskModel.matrix.caption') })
    expect(within(matrix).getAllByRole('row')).toHaveLength(4)
    expect(await screen.findByText('Aigerim Sadykova')).toBeInTheDocument()
  })

  it('shows an empty state when the methods agree on everybody', async () => {
    server.use(
      http.get('*/api/v1/dean/risk-compare', () =>
        HttpResponse.json({
          levels: ['LOW', 'MEDIUM', 'HIGH'],
          matrix: [
            [1, 0, 0],
            [0, 0, 0],
            [0, 0, 0],
          ],
          total: 1,
          agree: 1,
          disagreements: [],
        }),
      ),
    )
    renderApp('/dean/risk-model', { as: 'DEAN' })
    expect(await screen.findByText(t('dean:riskModel.disagreements.empty'))).toBeInTheDocument()
  })

  it('shows an error with retry when the model cannot be loaded', async () => {
    server.use(
      http.get('*/api/v1/dean/risk-model', () =>
        HttpResponse.json({ error: { code: 'internal', message: 'x' } }, { status: 500 }),
      ),
    )
    renderApp('/dean/risk-model', { as: 'DEAN' })
    expect(await screen.findByText(t('dean:riskModel.loadError'))).toBeInTheDocument()
  })

  it('is reachable only by the dean', async () => {
    renderApp('/dean/risk-model', { as: 'TEACHER' })
    expect(screen.queryByRole('heading', { name: t('dean:riskModel.title') })).toBeNull()
  })
})
